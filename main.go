// Rigway – márkafüggetlen rádió-központ.
//
// Egyetlen szolgáltatás fogja a rádiót (egy saját rigctld-n keresztül),
// rigctld-kompatibilis CAT-kaput ad a helyi programoknak (WSJT-X, logok),
// és böngészős felületet szolgál ki hanggal és vízeséssel. A rádiót a
// böngészős varázsló állítja be; a beállítás fájlba kerül, és a program
// újraindítása nélkül lép életbe.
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
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/hg0mv/Rigway/access"
	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/config"
	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/mixer"
	"github.com/hg0mv/Rigway/rig"
	"github.com/hg0mv/Rigway/setup"
	"github.com/hg0mv/Rigway/web"
)

type options struct {
	backend, catAddr, configPath, rigctl string
	flrigAddr, tciAddr                   string
	intPort                              int
	maxTX, poll                          time.Duration
	lanGateways                          bool
}

func main() {
	var (
		model    = flag.Int("model", 0, "Hamlib rádiómodell száma (rigctl -l listázza; 1 = dummy). Felülírja a mentett beállítást")
		device   = flag.String("device", "", "soros eszköz, pl. /dev/ttyUSB0 vagy COM3")
		speed    = flag.Int("speed", 0, "soros sebesség (0 = Hamlib alapértelmezés)")
		pttType  = flag.String("ptt-type", "", "PTT módja: RIG, DTR, RTS, NONE (alap: RIG)")
		audioDev = flag.String("audio-device", "", "hangeszköz nevének része, pl. PCM2902; \"test\" = teszthang")
		listAud  = flag.Bool("list-audio", false, "hangeszközök listázása és kilépés")
		cfgPath  = flag.String("config", config.DefaultPath(), "a beállításfájl helye")
		setPw    = flag.Bool("set-password", false, "a távoli elérés jelszavának beállítása és kilépés (a -config mellé kerül)")
		o        options
		httpAddr = flag.String("http", ":8080", "webes felület címe")
		httpsAdr = flag.String("https", ":8443", "HTTPS cím (a mikrofonhoz kell, ha nem localhostról nyitod); üres = kikapcsolva")
		certDir  = flag.String("cert-dir", defaultCertDir(), "a saját aláírású tanúsítvány helye")
	)
	flag.StringVar(&o.backend, "backend", "", "meglévő rigctld címe (pl. 127.0.0.1:4532); ha megadod, nem indul saját")
	flag.IntVar(&o.intPort, "internal-port", 0, "a saját rigctld belső portja (0 = olyan szabad port, amelyet a böngészők nem érnek el)")
	flag.StringVar(&o.catAddr, "cat", ":4532", "CAT-kapu címe (rigctld-kompatibilis)")
	flag.StringVar(&o.flrigAddr, "flrig", ":12345", "Flrig-kapu címe (XML-RPC, fldigi és a Hamlib FLRig modellje); üres = kikapcsolva")
	flag.StringVar(&o.tciAddr, "tci", ":50001", "TCI-kapu címe (WebSocket, JTDX, MSHV, Log4OM); üres = kikapcsolva")
	flag.BoolVar(&o.lanGateways, "lan-gateways", false, "a CAT-, Flrig- és TCI-kapu a hálózatról is elérhető (jelszó nélkül!)")
	flag.DurationVar(&o.maxTX, "max-tx", 3*time.Minute, "adási időkorlát (0 = nincs)")
	flag.DurationVar(&o.poll, "poll", 250*time.Millisecond, "lekérdezési időköz")
	flag.StringVar(&o.rigctl, "rigctld", "rigctld", "a rigctld program útvonala")
	flag.Parse()
	o.configPath = *cfgPath

	if *listAud {
		listAudio()
		return
	}

	store := access.OpenStore(authPath(o.configPath))
	if *setPw {
		if err := setPassword(store); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Flags given on the command line override the saved settings.
	set := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { set[f.Name] = true })
	override := func(s config.Station) config.Station {
		if set["model"] {
			s.Model = *model
		}
		if set["device"] {
			s.Device = *device
		}
		if set["speed"] {
			s.Speed = *speed
		}
		if set["ptt-type"] {
			s.PTTType = *pttType
		}
		if set["audio-device"] {
			s.AudioDevice = *audioDev
		}
		return s
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The HTTP servers live for the whole program; the radio side behind
	// them is rebuilt whenever the wizard saves new settings.
	current := &handlerSlot{}
	current.Store(http.NotFoundHandler())
	front := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current.Load().ServeHTTP(w, r)
	})
	// This machine gets in freely; others need HTTPS and a password.
	guard := &access.Guard{Store: store}
	_, guard.HTTPPort, _ = net.SplitHostPort(*httpAddr)
	if *httpsAdr != "" {
		_, guard.HTTPSPort, _ = net.SplitHostPort(*httpsAdr)
	}
	handler := guard.Wrap(front)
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
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	if _, p, err := net.SplitHostPort(*httpAddr); err == nil {
		log.Printf("webes felület: http://localhost:%s", p)
	}
	if !store.Enabled() {
		log.Printf("más gépről a webes felület nem érhető el, amíg nincs jelszó (Beállítás oldal vagy -set-password)")
	}

	for ctx.Err() == nil {
		saved, err := config.Load(o.configPath)
		if err != nil {
			log.Printf("beállítás: %v", err)
		}
		st := override(saved)
		restart := make(chan config.Station, 1)
		station(ctx, o, st, current, restart)
		select {
		case <-ctx.Done():
		case s := <-restart:
			log.Printf("új beállítás mentve, a rádió oldal újraindul (modell %d)", s.Model)
			set = map[string]bool{} // from now on the saved settings win
		}
	}

	sctx, c := context.WithTimeout(context.Background(), 2*time.Second)
	defer c()
	_ = srv.Shutdown(sctx)
	if tlsSrv != nil {
		_ = tlsSrv.Shutdown(sctx)
	}
}

// station runs the radio side with the given settings until ctx ends or
// the wizard applies new settings (sent on restart). It installs its web
// handler into current and tears everything down before returning.
func station(ctx context.Context, o options, st config.Station, current *handlerSlot, restart chan config.Station) {
	rctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var cleanup []func()
	defer func() {
		for i := len(cleanup) - 1; i >= 0; i-- {
			cleanup[i]()
		}
	}()

	var applyOnce sync.Once
	var wiz *web.Setup
	wiz = &web.Setup{
		Rigctl:     o.rigctl,
		Current:    func() config.Station { return st },
		NeedsSetup: !st.Configured() && o.backend == "",
		Apply: func(s config.Station) error {
			if err := config.Save(o.configPath, s); err != nil {
				return fmt.Errorf("mentés: %w", err)
			}
			applyOnce.Do(func() {
				// Hide this station's state at once, so nobody reads the
				// old radio's state as the answer to the new settings.
				h := hub.New(rig.NewClient("127.0.0.1:1"))
				h.SetError("újraindítás az új beállítással…")
				current.Store(web.Handler(h, nil, wiz))
				restart <- s
				cancel()
			})
			return nil
		},
	}

	if wiz.NeedsSetup {
		h := hub.New(rig.NewClient("127.0.0.1:1"))
		h.SetError("nincs beállított rádió – nyisd meg a varázslót")
		cleanup = append(cleanup, h.Close)
		current.Store(web.Handler(h, nil, wiz))
		log.Printf("nincs beállított rádió: a varázsló a webes felületen fut")
		<-rctx.Done()
		return
	}

	// Until the radio answers, the UI shows that we are connecting (and the
	// previous station's state is gone).
	wait := hub.New(rig.NewClient("127.0.0.1:1"))
	wait.SetError("csatlakozás a rádióhoz…")
	current.Store(web.Handler(wait, nil, wiz))

	// Set once the hub exists, for the restart callback below.
	var radio atomic.Pointer[hub.Hub]

	addr := o.backend
	if addr == "" {
		ptt := st.PTTType
		if ptt == "" {
			ptt = "RIG"
		}
		port, err := internalPort(o.intPort)
		if err != nil {
			log.Printf("rádió: %v", err)
			wait.SetError("a rádió nem indult: " + err.Error())
			<-rctx.Done()
			wait.Close()
			return
		}
		// Keep trying, with the UI up so the wizard can fix the settings.
		d := rig.StartDaemonRetrying(rctx, rig.DaemonConfig{
			Binary: o.rigctl, Model: st.Model, Device: st.Device, Speed: st.Speed, PTTType: ptt, Port: port,
			OnRestart: func() {
				if h := radio.Load(); h != nil {
					h.RadioRestarted()
				}
			},
		}, 5*time.Second, func(err error) {
			log.Printf("rádió: %v (5 másodpercenként újrapróbálom)", err)
			wait.SetError("a rádió nem indult, újrapróbálom: " + err.Error())
		})
		if d == nil { // new settings or shutdown
			wait.Close()
			return
		}
		cleanup = append(cleanup, d.Stop)
		addr = d.Addr
		log.Printf("rigctld elindult (modell %d) a %s címen", st.Model, addr)
	}
	cleanup = append(cleanup, wait.Close)

	h := hub.New(rig.NewClient(addr))
	h.MaxTX = o.maxTX
	radio.Store(h)
	cleanup = append(cleanup, func() {
		_ = h.ReleasePTT(h.PTTOwner())
		h.Close()
		h.Rig().Close()
	})
	go h.Run(rctx, o.poll)

	ln, err := listenRetry(o.catAddr, o.lanGateways)
	if err != nil {
		log.Printf("CAT-kapu: %v", err)
	} else {
		cleanup = append(cleanup, func() { ln.Close() })
		gw := &hub.CATGateway{Hub: h, Backend: addr}
		go func() { _ = gw.Serve(ln) }()
		log.Printf("CAT-kapu: %s (WSJT-X-ben: Hamlib NET rigctl, cím: localhost:%s)", ln.Addr(), portOf(ln.Addr()))
	}

	xcvr := rigName(o.rigctl, st.Model)
	if o.flrigAddr != "" {
		if ln, err := listenRetry(o.flrigAddr, o.lanGateways); err != nil {
			log.Printf("Flrig-kapu: %v", err)
		} else {
			cleanup = append(cleanup, func() { ln.Close() })
			gw := &hub.FlrigGateway{Hub: h, Xcvr: xcvr}
			go func() { _ = gw.Serve(ln) }()
			log.Printf("Flrig-kapu: %s (fldigiben: flrig, port %s; WSJT-X-ben: FLRig FLRig, localhost:%s)", ln.Addr(), portOf(ln.Addr()), portOf(ln.Addr()))
		}
	}
	if o.tciAddr != "" {
		if ln, err := listenRetry(o.tciAddr, o.lanGateways); err != nil {
			log.Printf("TCI-kapu: %v", err)
		} else {
			cleanup = append(cleanup, func() { ln.Close() })
			gw := &hub.TCIGateway{Hub: h, Device: xcvr}
			go func() { _ = gw.Serve(ln) }()
			log.Printf("TCI-kapu: %s (a kliensben: localhost:%s)", ln.Addr(), portOf(ln.Addr()))
		}
	}

	var eng *audio.Engine
	var extra []web.Option
	if st.AudioDevice != "" {
		var dev audio.Device
		if st.AudioDevice == "test" {
			dev = audio.NewToneDevice()
		} else if sc, err := audio.OpenSoundCard(st.AudioDevice); err != nil {
			log.Printf("hang: %v", err)
		} else {
			dev = sc
		}
		if dev != nil {
			e := audio.NewEngine(dev)
			if err := e.Start(); err != nil {
				log.Printf("hang: %v", err)
				e.Close()
			} else {
				eng = e
				cleanup = append(cleanup, e.Close)
				log.Printf("hang bekapcsolva: %s", st.AudioDevice)
				// Levels only for a real card, and where PipeWire's tools exist.
				if m := mixer.New(); m != nil && st.AudioDevice != "test" {
					extra = append(extra, web.WithMixer(m))
				}
			}
		}
	}

	current.Store(web.Handler(h, eng, wiz, extra...))
	// Pages opened while connecting listen to the placeholder: end their
	// streams, so that they reconnect to the radio.
	wait.Close()
	<-rctx.Done()
}

// internalPort picks the port of our own rigctld. It takes commands from
// anyone who connects, also from a web page's POST, and it cannot ask for a
// password, so by default it gets a port browsers refuse to use.
func internalPort(chosen int) (int, error) {
	if chosen == 0 {
		return access.PrivatePort()
	}
	if !access.BrowserBlocked(chosen) {
		log.Printf("FIGYELEM: a %d belső portot egy ezen a gépen megnyitott weboldal is eléri, és adásba kapcsolhatja a rádiót", chosen)
	}
	return chosen, nil
}

// rigName is the radio's name from Hamlib's list, for the gateways that
// report it ("Rigway" if unknown, e.g. with -backend).
func rigName(rigctl string, model int) string {
	if model > 0 {
		if rigs, err := setup.Rigs(rigctl); err == nil {
			for _, r := range rigs {
				if r.Model == model {
					return r.Mfg + " " + r.Name
				}
			}
		}
	}
	return "Rigway"
}

// handlerSlot holds the web handler of the running station.
type handlerSlot struct{ p atomic.Pointer[http.Handler] }

func (s *handlerSlot) Store(h http.Handler) { s.p.Store(&h) }
func (s *handlerSlot) Load() http.Handler   { return *s.p.Load() }

// listenRetry waits briefly for the port, which the previous run may still
// be releasing.
func listenRetry(addr string, lan bool) (net.Listener, error) {
	var err error
	for i := 0; i < 20; i++ {
		var ln net.Listener
		if ln, err = access.Listen(addr, lan); err == nil {
			if a, ok := ln.Addr().(*net.TCPAddr); ok && !a.IP.IsLoopback() {
				log.Printf("FIGYELEM: a %s kapu jelszó nélkül elérhető a hálózatról", addr)
			}
			return ln, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, err
}

func listAudio() {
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
}

func portOf(a net.Addr) string {
	_, p, _ := net.SplitHostPort(a.String())
	return p
}

func defaultCertDir() string {
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "rigway")
	}
	return "rigway-cert"
}
