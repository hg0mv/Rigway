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
	"github.com/hg0mv/Rigway/msg"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/hg0mv/Rigway/access"
	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/config"
	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/mixer"
	"github.com/hg0mv/Rigway/remote"
	"github.com/hg0mv/Rigway/rig"
	"github.com/hg0mv/Rigway/setup"
	newrelease "github.com/hg0mv/Rigway/update" // the tests have an "update" flag
	"github.com/hg0mv/Rigway/version"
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
		model    = flag.Int("model", 0, "Hamlib radio model number (rigctl -l lists them; 1 = dummy). Overrides the saved setting")
		device   = flag.String("device", "", "serial device, e.g. /dev/ttyUSB0 or COM3")
		speed    = flag.Int("speed", 0, "serial speed (0 = Hamlib default)")
		pttType  = flag.String("ptt-type", "", "PTT type: RIG, DTR, RTS, NONE (default: RIG)")
		audioDev = flag.String("audio-device", "", "part of the audio device name, e.g. PCM2902; \"test\" = test tone")
		listAud  = flag.Bool("list-audio", false, "list audio devices and exit")
		cfgPath  = flag.String("config", config.DefaultPath(), "path of the settings file")
		setPw    = flag.Bool("set-password", false, "set the password for remote access and exit (stored next to -config)")
		o        options
		showVer  = flag.Bool("version", false, "print the version and exit")
		httpAddr = flag.String("http", ":8080", "web interface address")
		httpsAdr = flag.String("https", ":8443", "HTTPS address (needed for the microphone unless opened on localhost); empty = off")
		certDir  = flag.String("cert-dir", defaultCertDir(), "where the self-signed certificate is kept")
	)
	flag.StringVar(&o.backend, "backend", "", "address of a running rigctld (e.g. 127.0.0.1:4532); if given, none is started")
	flag.IntVar(&o.intPort, "internal-port", 0, "internal port of our own rigctld (0 = a free port that browsers cannot reach)")
	flag.StringVar(&o.catAddr, "cat", ":4532", "CAT gateway address (rigctld compatible)")
	flag.StringVar(&o.flrigAddr, "flrig", ":12345", "Flrig gateway address (XML-RPC, fldigi and Hamlib's FLRig model); empty = off")
	flag.StringVar(&o.tciAddr, "tci", ":50001", "TCI gateway address (WebSocket, JTDX, MSHV, Log4OM); empty = off")
	flag.BoolVar(&o.lanGateways, "lan-gateways", false, "make the CAT, Flrig and TCI gateways reachable from the network (without a password!)")
	flag.DurationVar(&o.maxTX, "max-tx", 3*time.Minute, "transmit time limit (0 = none)")
	flag.DurationVar(&o.poll, "poll", 250*time.Millisecond, "polling interval")
	flag.StringVar(&o.rigctl, "rigctld", "", "path of the rigctld program (default: the one next to Rigway, else from PATH)")
	flag.Parse()
	o.configPath = *cfgPath
	o.rigctl = findRigctld(o.rigctl, exeDir(), runtime.GOOS)

	if *showVer {
		fmt.Println("Rigway " + version.String())
		return
	}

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

	log.Printf("Rigway %s", version.String())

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
	// Phones paired over the internet talk to whatever radio is current.
	var radio atomic.Pointer[hub.Hub]
	remotePath := filepath.Join(filepath.Dir(o.configPath), "remote.json")
	var sound atomic.Pointer[audio.Engine]
	phones := remote.NewAgent(radio.Load, sound.Load)
	phoneSettings := web.RemoteSettings(remotePath, phones)
	// Says when a newer release is out, if the owner turned that on.
	updates := newrelease.New(filepath.Join(filepath.Dir(o.configPath), "update.json"), version.Number)
	go updates.Run(ctx)
	updateSettings := web.UpdateSettings(updates)
	front := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/update" {
			updateSettings.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/remote") {
			phoneSettings.ServeHTTP(w, r)
			return
		}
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
			log.Fatalf("certificate: %v", err)
		}
		tlsSrv = &http.Server{Addr: *httpsAdr, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
			TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}}
		go func() {
			if err := tlsSrv.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
				log.Printf("HTTPS: %v", err)
			}
		}()
		log.Printf("HTTPS: https://<this-machine's-address>%s (self-signed certificate, the browser asks once)", *httpsAdr)
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	if _, p, err := net.SplitHostPort(*httpAddr); err == nil {
		log.Printf("web interface: http://localhost:%s", p)
	}
	if !store.Enabled() {
		log.Printf("the web interface is not reachable from other machines until a password is set (Setup page or -set-password)")
	}

	if settings, err := remote.Load(remotePath); err != nil {
		log.Printf("remote access settings: %v", err)
	} else {
		phones.Apply(settings)
	}
	defer phones.Apply(remote.Settings{})

	for ctx.Err() == nil {
		saved, err := config.Load(o.configPath)
		if err != nil {
			log.Printf("settings: %v", err)
		}
		st := override(saved)
		restart := make(chan config.Station, 1)
		station(ctx, o, st, current, &radio, &sound, restart)
		select {
		case <-ctx.Done():
		case s := <-restart:
			log.Printf("new settings saved, restarting the radio side (model %d)", s.Model)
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
func station(ctx context.Context, o options, st config.Station, current *handlerSlot, radio *atomic.Pointer[hub.Hub], sound *atomic.Pointer[audio.Engine], restart chan config.Station) {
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
				return msg.Wrap("setup.save_failed", err)
			}
			applyOnce.Do(func() {
				// Hide this station's state at once, so nobody reads the
				// old radio's state as the answer to the new settings.
				h := hub.New(rig.NewClient("127.0.0.1:1"))
				h.SetError(msg.New("state.restarting"))
				radio.Store(h)
				current.Store(web.Handler(h, nil, wiz))
				restart <- s
				cancel()
			})
			return nil
		},
	}

	if wiz.NeedsSetup {
		h := hub.New(rig.NewClient("127.0.0.1:1"))
		h.SetError(msg.New("state.no_rig"))
		cleanup = append(cleanup, h.Close)
		radio.Store(h)
		current.Store(web.Handler(h, nil, wiz))
		log.Printf("no radio configured: the setup page is running in the web interface")
		<-rctx.Done()
		return
	}

	// Until the radio answers, the UI shows that we are connecting (and the
	// previous station's state is gone).
	wait := hub.New(rig.NewClient("127.0.0.1:1"))
	wait.SetError(msg.New("state.connecting"))
	radio.Store(wait)
	current.Store(web.Handler(wait, nil, wiz))

	// Set once the hub exists, for the restart callback below.
	var own atomic.Pointer[hub.Hub]

	addr := o.backend
	if addr == "" {
		ptt := st.PTTType
		if ptt == "" {
			ptt = "RIG"
		}
		port, err := internalPort(o.intPort)
		if err != nil {
			log.Printf("radio: %v", err)
			wait.SetError(msg.Wrap("state.start_failed", err))
			<-rctx.Done()
			wait.Close()
			return
		}
		// Keep trying, with the UI up so the wizard can fix the settings.
		d := rig.StartDaemonRetrying(rctx, rig.DaemonConfig{
			Binary: o.rigctl, Model: st.Model, Device: st.Device, Speed: st.Speed, PTTType: ptt, Port: port,
			OnRestart: func() {
				if h := own.Load(); h != nil {
					h.RadioRestarted()
				}
			},
		}, 5*time.Second, func(err error) {
			log.Printf("radio: %v (retrying every 5 seconds)", err)
			wait.SetError(msg.Wrap("state.retrying", err))
		})
		if d == nil { // new settings or shutdown
			wait.Close()
			return
		}
		cleanup = append(cleanup, d.Stop)
		addr = d.Addr
		log.Printf("rigctld started (model %d) at %s", st.Model, addr)
	}
	cleanup = append(cleanup, wait.Close)

	h := hub.New(rig.NewClient(addr))
	h.MaxTX = o.maxTX
	own.Store(h)
	radio.Store(h)
	cleanup = append(cleanup, func() {
		_ = h.ReleasePTT(h.PTTOwner())
		h.Close()
		h.Rig().Close()
	})
	go h.Run(rctx, o.poll)

	ln, err := listenRetry(o.catAddr, o.lanGateways)
	if err != nil {
		log.Printf("CAT gateway: %v", err)
	} else {
		cleanup = append(cleanup, func() { ln.Close() })
		gw := &hub.CATGateway{Hub: h, Backend: addr}
		go func() { _ = gw.Serve(ln) }()
		log.Printf("CAT gateway: %s (in WSJT-X: Hamlib NET rigctl, address: localhost:%s)", ln.Addr(), portOf(ln.Addr()))
	}

	xcvr := rigName(o.rigctl, st.Model)
	if o.flrigAddr != "" {
		if ln, err := listenRetry(o.flrigAddr, o.lanGateways); err != nil {
			log.Printf("Flrig gateway: %v", err)
		} else {
			cleanup = append(cleanup, func() { ln.Close() })
			gw := &hub.FlrigGateway{Hub: h, Xcvr: xcvr}
			go func() { _ = gw.Serve(ln) }()
			log.Printf("Flrig gateway: %s (in fldigi: flrig, port %s; in WSJT-X: FLRig FLRig, localhost:%s)", ln.Addr(), portOf(ln.Addr()), portOf(ln.Addr()))
		}
	}
	if o.tciAddr != "" {
		if ln, err := listenRetry(o.tciAddr, o.lanGateways); err != nil {
			log.Printf("TCI gateway: %v", err)
		} else {
			cleanup = append(cleanup, func() { ln.Close() })
			gw := &hub.TCIGateway{Hub: h, Device: xcvr}
			go func() { _ = gw.Serve(ln) }()
			log.Printf("TCI gateway: %s (in the client: localhost:%s)", ln.Addr(), portOf(ln.Addr()))
		}
	}

	var eng *audio.Engine
	var extra []web.Option
	if st.AudioDevice != "" {
		var dev audio.Device
		if st.AudioDevice == "test" {
			dev = audio.NewToneDevice()
		} else if sc, err := audio.OpenSoundCard(st.AudioDevice); err != nil {
			log.Printf("audio: %v", err)
		} else {
			dev = sc
		}
		if dev != nil {
			e := audio.NewEngine(dev)
			if err := e.Start(); err != nil {
				log.Printf("audio: %v", err)
				e.Close()
			} else {
				eng = e
				sound.Store(e)
				cleanup = append(cleanup, e.Close, func() { sound.Store(nil) }) // cleanups run backwards
				log.Printf("audio on: %s", st.AudioDevice)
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
		log.Printf("WARNING: internal port %d can be reached by a web page opened on this machine, which could key the radio", chosen)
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
				log.Printf("WARNING: gateway %s is reachable from the network without a password", addr)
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
	fmt.Println("Capture devices (the radio's receive audio):")
	for _, n := range capt {
		fmt.Println("  " + n)
	}
	fmt.Println("Playback devices (the radio's transmit audio):")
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
