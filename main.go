// Rigway – 0. fázis prototípus.
//
// Egyetlen szolgáltatás fogja a rádiót (egy saját rigctld-n keresztül),
// rigctld-kompatibilis CAT-kaput ad a helyi programoknak (WSJT-X, logok),
// és böngészős VFO-felületet szolgál ki.
package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/rig"
	"github.com/hg0mv/Rigway/web"
)

func main() {
	var (
		model    = flag.Int("model", 1, "Hamlib rádiómodell száma (rigctl -l listázza; 1 = dummy)")
		device   = flag.String("device", "", "soros eszköz, pl. /dev/ttyUSB0")
		speed    = flag.Int("speed", 0, "soros sebesség (0 = Hamlib alapértelmezés)")
		pttType  = flag.String("ptt-type", "RIG", "PTT módja: RIG, DTR, RTS, NONE")
		backend  = flag.String("backend", "", "meglévő rigctld címe (pl. 127.0.0.1:4532); ha megadod, nem indul saját")
		intPort  = flag.Int("internal-port", 4534, "a saját rigctld belső portja")
		catAddr  = flag.String("cat", ":4532", "CAT-kapu címe (rigctld-kompatibilis)")
		httpAddr = flag.String("http", ":8080", "webes felület címe")
		maxTX    = flag.Duration("max-tx", 3*time.Minute, "adási időkorlát (0 = nincs)")
		poll     = flag.Duration("poll", 250*time.Millisecond, "lekérdezési időköz")
		audioDev = flag.String("audio-device", "", "hangeszköz nevének része, pl. \"USB Audio CODEC\"; \"test\" = teszthang; üres = nincs hang")
		listAud  = flag.Bool("list-audio", false, "hangeszközök listázása és kilépés")
		httpsAdr = flag.String("https", ":8443", "HTTPS cím (a mikrofonhoz kell, ha nem localhostról nyitod); üres = kikapcsolva")
		certDir  = flag.String("cert-dir", defaultCertDir(), "a saját aláírású tanúsítvány helye")
	)
	flag.Parse()

	if *listAud {
		capt, play, err := audio.ListDevices()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Felvevő eszközök (a rádió vételi hangja):")
		for _, n := range capt {
			fmt.Println("  " + n)
		}
		fmt.Println("Lejátszó eszközök (a rádió adási hangja):")
		for _, n := range play {
			fmt.Println("  " + n)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := *backend
	if addr == "" {
		cmd, a, err := rig.StartDaemon(ctx, rig.DaemonConfig{
			Model: *model, Device: *device, Speed: *speed, PTTType: *pttType, Port: *intPort,
		})
		if err != nil {
			log.Fatal(err)
		}
		defer func() { _ = cmd.Process.Kill() }()
		addr = a
		log.Printf("rigctld elindult (modell %d) a %s címen", *model, addr)
	}

	h := hub.New(rig.NewClient(addr))
	h.MaxTX = *maxTX
	go h.Run(ctx, *poll)

	ln, err := net.Listen("tcp", *catAddr)
	if err != nil {
		log.Fatalf("CAT-kapu: %v", err)
	}
	gw := &hub.CATGateway{Hub: h, Backend: addr}
	go func() { _ = gw.Serve(ln) }()
	log.Printf("CAT-kapu: %s (WSJT-X-ben: Hamlib NET rigctl, cím: localhost:%s)", ln.Addr(), portOf(ln.Addr()))

	var eng *audio.Engine
	if *audioDev != "" {
		var dev audio.Device
		if *audioDev == "test" {
			dev = audio.NewToneDevice()
		} else {
			sc, err := audio.OpenSoundCard(*audioDev)
			if err != nil {
				log.Fatalf("hang: %v", err)
			}
			dev = sc
		}
		eng = audio.NewEngine(dev)
		if err := eng.Start(); err != nil {
			log.Fatalf("hang: %v", err)
		}
		defer eng.Close()
		log.Printf("hang bekapcsolva: %s", *audioDev)
	}

	handler := web.Handler(h, eng)
	srv := &http.Server{Addr: *httpAddr, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	var tlsSrv *http.Server
	if *httpsAdr != "" {
		cert, err := web.LoadOrCreateCert(*certDir)
		if err != nil {
			log.Fatalf("tanúsítvány: %v", err)
		}
		tlsSrv = &http.Server{Addr: *httpsAdr, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
			TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}}
		go func() {
			if err := tlsSrv.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
				log.Printf("HTTPS: %v", err)
			}
		}()
		log.Printf("HTTPS: https://<ennek-a-gépnek-a-címe>%s (saját aláírású tanúsítvány, a böngésző egyszer rákérdez)", *httpsAdr)
	}
	go func() {
		<-ctx.Done()
		ln.Close()
		sctx, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		_ = h.ReleasePTT(h.PTTOwner())
		_ = srv.Shutdown(sctx)
		if tlsSrv != nil {
			_ = tlsSrv.Shutdown(sctx)
		}
	}()
	log.Printf("webes felület: http://localhost%s", *httpAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func defaultCertDir() string {
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "rigway")
	}
	return "rigway-cert"
}

func portOf(a net.Addr) string {
	_, p, _ := net.SplitHostPort(a.String())
	return p
}
