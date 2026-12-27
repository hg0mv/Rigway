# Hitelesítés – megvalósítási terv

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Más gépről csak jelszóval és HTTPS-en lehessen elérni a Rigwayt, a kapuk alapból helyben figyeljenek, és idegen weboldal ne tudjon parancsot adni.

**Architecture:** Új `access` csomag: jelszótár, HTTP-őr és kapu-figyelő. Az őr a `main.go` közös `front` kezelőjét csomagolja be, így a `web` csomag útvonalai változatlanok, és a rádió-oldal újraindulása sem érinti. A kapuk saját, protokollszintű ellenőrzést kapnak a `hub` csomagban.

**Tech Stack:** Go (`net/http`), `golang.org/x/crypto/bcrypt`, `golang.org/x/term`, beágyazott HTML.

**Spec:** `docs/superpowers/specs/2026-12-27-hitelesites-design.md`

## Global Constraints

- `go.mod`: `go 1.22` marad. Függőségek: `golang.org/x/crypto v0.31.0`, `golang.org/x/term v0.27.0`.
- Ezen a gépen a mostani használat változatlan: jelszó nélkül megy a böngésző, WSJT-X, fldigi, JTDX.
- Legkisebb jelszóhossz 8 karakter; süti 30 nap, `HttpOnly`, `Secure`, `SameSite=Strict`.
- Jelszó csak helyi kérésből vagy parancssorból állítható.
- A felhasználónak szóló szövegek magyarul, a kódmegjegyzések angolul.
- A tesztek nem nyúlhatnak a valódi rádióhoz: csak Hamlib dummy vagy kamu `rigctld`, véletlen portokon.
- Minden commit vége: `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.

## Review Focus

1. Jelszócsere, miközben egy távoli böngésző nyitott eseményfolyammal ad: a folyamnak meg kell szakadnia, a PTT-nek el kell engednie (4. feladat).
2. Sérült vagy olvashatatlan `auth.json`: kívülről minden tiltva, helyből működik (3. és 4. feladat).
3. Ékezetes vagy nagyon hosszú jelszó: a 8 karakter karakterben számít, 72 bájt fölött érthető hibaüzenet (3. feladat).
4. Telefonról `http://gepnev:8080`: átirányítás `https://gepnev:8443`-ra, ugyanazzal a névvel (4. feladat).
5. IPv6 nélküli gép, illetve `::ffff:127.0.0.1` cím: a kapuk elindulnak, a helyi kérés helyinek számít (2. és 4. feladat).

---

### Task 1: A kapuk elutasítják a weboldalakról jövő kéréseket

**Files:**
- Modify: `hub/catgw.go`, `hub/flrig.go`, `hub/tci.go`
- Test: `hub/origin_test.go` (új; a `serveOn`, `recordingRig`, `xmlrpc` segédek a meglévő tesztekben vannak)

**Interfaces:**
- Produces: `func looksLikeHTTP(line string) bool` a `catgw.go`-ban. Más csomag nem használja.

- [ ] **Step 1: Elbukó tesztek**

```go
func TestCATRejectsHTTP(t *testing.T) {
	d, err := rig.StartDaemon(context.Background(), rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: freePort(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	h := New(rig.NewClient(d.Addr))
	defer h.Rig().Close()
	addr := serveOn(t, (&CATGateway{Hub: h, Backend: d.Addr}).Serve)
	c := dialCAT(t, addr)
	fmt.Fprint(c.c, "POST / HTTP/1.1\r\nHost: x\r\nContent-Length: 4\r\n\r\nT 1\n")
	c.c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if b, _ := io.ReadAll(c.rd); len(b) != 0 {
		t.Fatalf("válasz érkezett: %q", b)
	}
	if on, _ := h.Rig().PTT(); on || h.PTTOwner() != "" {
		t.Fatal("HTTP-kérés adásba kapcsolta a rádiót")
	}
}

func TestFlrigRejectsBrowser(t *testing.T) // POST "Origin: http://evil.example" fejléccel, rig.set_ptt 1
// elvárás: resp.StatusCode == 403, h.PTTOwner() == ""

func TestTCIRejectsBrowser(t *testing.T) // websocket.Dial HTTPHeader{"Origin": {"http://evil.example"}}
// elvárás: a Dial hibát ad, resp.StatusCode == 403
```

- [ ] **Step 2:** `go test -count=1 -run 'Rejects' ./hub/` — Expected: mindhárom FAIL (a PTT bekapcsol, illetve a kapcsolat létrejön).
- [ ] **Step 3: Megvalósítás.** `catgw.go`: ha egy sor `GET|POST|PUT|HEAD|OPTIONS|DELETE|PATCH|CONNECT|TRACE` és szóköz kezdetű, a kapcsolat bontása, mielőtt bármi a backendhez menne. `flrig.go` és `tci.go`: nem üres `Origin` fejléc esetén 403. A `tci.go`-ban a `websocket.AcceptOptions{InsecureSkipVerify: true}` (ez a könyvtár eredetellenőrzését kapcsolja ki, a TLS-hez nincs köze) törlendő: a saját 403-as ellenőrzés után az alapértelmezett eredetellenőrzés is maradjon bekapcsolva.
- [ ] **Step 4:** `go test -count=1 ./hub/` — Expected: `ok`. (Ismert: a `TestGatewayWithDummyRig` néha `F 14074000: EOF`-fal bukik; ekkor futtasd újra, és jelezd.)
- [ ] **Step 5: Próba valódi klienssel.** A Rigway újraindítása után a felhasználó indítsa a JTDX-et (`~/.local/opt/jtdx/bin/jtdx -r Rigway`). Expected: `tci#N csatlakozott` a naplóban. Ha 403-at kap, a naplózott `Origin` értékkel állj meg, és egyeztess (a spec ezt kockázatként jelöli). Ugyanígy fldigi és WSJT-X.
- [ ] **Step 6: Commit** — `hub: refuse requests coming from web pages`

---

### Task 2: A kapuk alapból csak helyben figyelnek

**Files:**
- Create: `access/listen.go`, `access/listen_test.go`
- Modify: `main.go` (`listenRetry`, `-lan-gateways` kapcsoló, `options.lanGateways bool`), `README.md` (kapcsolótábla, TCI/Flrig szakasz)

**Interfaces:**
- Produces: `func Listen(addr string, lan bool) (net.Listener, error)`. Üres hosztrésznél (`":4532"`) `lan == false` esetén `127.0.0.1` és `::1` együtt, egy listenerként; a `::1` hiánya nem hiba. Megadott hosztrésznél pontosan azt figyeli.

- [ ] **Step 1: Elbukó tesztek**
  - `TestListenIsLoopbackByDefault`: `Listen(":0", false)`; `Addr()` IP-je loopback; `127.0.0.1:<port>` elérhető; ha a gépnek van nem-loopback IPv4 címe, azon a `net.DialTimeout` hibát ad.
  - `TestListenBothFamilies`: ha `::1` elérhető a gépen, ugyanazon a porton `127.0.0.1` és `[::1]` is fogad, és mindkét kapcsolat megjön az `Accept`-ből.
  - `TestListenLAN`: `Listen(":0", true)` címe nem loopback (`IsUnspecified()`).
  - `TestCloseFreesPort`: `Close` után az `Accept` hibát ad, és ugyanarra a portra újra lehet figyelni.
- [ ] **Step 2:** `go test ./access/` — Expected: FAIL, `undefined: Listen`.
- [ ] **Step 3: Megvalósítás.** A két listener egy `net.Listener`-ré fésülve (csatornán át), hogy a kapuk `Serve` függvénye egyszer fusson; a `FlrigGateway.Serve` kétszeri hívása versenyhelyzetet adna. `main.go`: a `listenRetry` az `access.Listen`-t hívja; `lan` esetén egy figyelmeztető sor: `FIGYELEM: a CAT-, Flrig- és TCI-kapu jelszó nélkül elérhető a hálózatról`.
- [ ] **Step 4:** `go test -count=1 ./...` — Expected: minden `ok`.
- [ ] **Step 5: Commit** — `Gateways listen on loopback unless -lan-gateways is set`

---

### Task 3: Jelszótár és munkamenetek

**Files:**
- Create: `access/store.go`, `access/store_test.go`
- Modify: `go.mod`, `go.sum`

**Interfaces:**
- Produces:
  - `func OpenStore(path string) *Store` — `path` az `auth.json`; minden művelet frissen olvassa, így a parancssori jelszócsere futó szerverre is hat.
  - `func (s *Store) SetPassword(pw string) error` — üres `pw` törli a jelszót.
  - `func (s *Store) Enabled() bool`, `func (s *Store) Check(pw string) bool`
  - `func (s *Store) NewSession(now time.Time) (string, error)`
  - `func (s *Store) Valid(token string, now time.Time) bool`
  - `const SessionLife = 30 * 24 * time.Hour`

A jelszó külön fájlba kerül, nem a `config.json`-ba, mert a varázsló a `Station`-t egészben írja felül. A munkamenet aláírt lejárati idő (HMAC-SHA256), a titok az `auth.json`-ban van, és minden jelszócserekor új.

- [ ] **Step 1: Elbukó tesztek**
  - `TestNoPasswordByDefault`: hiányzó fájlnál `Enabled()==false`, `Check("")==false`.
  - `TestSetAndCheck`: `SetPassword("hosszú jelszó")` után `Check` igaz, más jelszóra hamis; a fájl módja `0600`, és nem tartalmazza a jelszót.
  - `TestPasswordLength`: `"árvíztű"` (7 karakter) hiba; `"árvíztűr"` (8) siker; `strings.Repeat("a", 73)` hiba, az üzenetben `72`.
  - `TestSessions`: a token `now`-kor és `now+SessionLife-time.Minute`-kor érvényes, `now+SessionLife+time.Minute`-kor nem; módosított token nem; új `OpenStore` ugyanarra a fájlra elfogadja (újraindítás).
  - `TestPasswordChangeEndsSessions`: `SetPassword` után a régi token érvénytelen.
  - `TestCorruptFileFailsClosed`: szemét a fájlban → `Enabled()==false`, `Check` és `Valid` hamis.
- [ ] **Step 2:** `go test ./access/` — Expected: FAIL, `undefined: OpenStore`.
- [ ] **Step 3: Megvalósítás.** `go get golang.org/x/crypto@v0.31.0`; bcrypt `DefaultCost`; atomikus írás, ahogy a `config.Save` teszi.
- [ ] **Step 4:** `go test -count=1 ./access/` — Expected: `ok`.
- [ ] **Step 5: Commit** — `access: password store and signed sessions`

---

### Task 4: HTTP-őr

**Files:**
- Create: `access/guard.go`, `access/guard_test.go`

**Interfaces:**
- Consumes: a 3. feladat `Store` típusa.
- Produces: `type Guard struct { Store *Store; HTTPSPort string; Now func() time.Time; Recheck time.Duration }` és `func (g *Guard) Wrap(next http.Handler) http.Handler`. `Recheck` alapértéke 2 s. Saját végpontok:
  - `POST /api/login` `{"password":"…"}` → 204 és `rigway_session` süti; rossz jelszó 401; 5 egymás utáni hiba után 1 percig 429 címenként.
  - `GET /api/auth` → `{"local":bool,"passwordSet":bool}`
  - `POST /api/password` `{"password":"…"}` → csak helyi kérésből 204, egyébként 403.

Szabályok sorrendben:
1. Ha van `Origin`, a hosztja egyezzen a `Host`-tal (kis-nagybetű nem számít), különben 403. A `null` is 403.
2. Helyi (`RemoteAddr` loopback **és** a `Host` neve `localhost`, `127.0.0.1` vagy `::1`): tovább.
3. Nincs jelszó: 403, `A Rigway más gépről csak jelszóval érhető el. Állítsd be a Rigwayt futtató gépen, a Beállítás oldalon.`
4. Nem TLS: GET → 302 a `https://<ugyanaz a név>:<HTTPSPort>` címre; más módszer 403. Üres `HTTPSPort` → 403.
5. `/login.html` és `POST /api/login`: tovább.
6. Érvénytelen süti: `/api/*` → 401, más → 302 `/login.html`.
7. Érvényes süti: tovább, a kérés kontextusa megszakad, ha a süti közben érvénytelenné válik.

- [ ] **Step 1: Elbukó tesztek** `httptest.NewRequest`-tel, a `next` kezelő 200-at ad. Táblázatos teszt, minimum ezek a sorok:

| RemoteAddr | Host | TLS | Origin | jelszó | süti | elvárás |
| --- | --- | --- | --- | --- | --- | --- |
| 127.0.0.1:5 | localhost:8080 | nem | – | nincs | – | 200 |
| [::1]:5 | [::1]:8080 | nem | – | van | – | 200 |
| [::ffff:127.0.0.1]:5 | 127.0.0.1:8080 | nem | – | van | – | 200 |
| 127.0.0.1:5 | localhost:8080 | nem | http://evil.example | nincs | – | 403 |
| 127.0.0.1:5 | evil.example:8080 | nem | http://evil.example:8080 | nincs | – | 403 |
| 192.168.1.9:5 | 192.168.1.2:8080 | nem | – | nincs | – | 403 |
| 192.168.1.9:5 | gepnev:8080 | nem | – | van | – | 302 → `https://gepnev:8443/` |
| 192.168.1.9:5 | gepnev:8443 | igen | – | van | – | 302 → `/login.html`; `/api/state` 401 |
| 192.168.1.9:5 | gepnev:8443 | igen | – | van | jó | 200 |

  Továbbá:
  - `TestEveryRouteIsProtected`: távoli, süti nélkül a `/`, `/setup.html`, `/micdsp.js`, `/api/state`, `/api/events`, `/api/audio`, `/api/setup`, `/api/ptt` egyike sem éri el a `next`-et.
  - `TestLogin`: jó jelszóra süti a három jelzővel és `MaxAge` 2592000; a süti átjut; 5 rossz után a jó jelszó is 429, a `Now` 61 s-mal előrébb állítva újra 204.
  - `TestPasswordOnlyLocally`: távoli, érvényes sütivel is 403; helyből 204.
  - `TestPasswordChangeCutsOpenRequest`: `Recheck: 20*time.Millisecond`; a `next` a `r.Context().Done()`-ra vár; `SetPassword` után 1 s-on belül visszatér.
- [ ] **Step 2:** `go test ./access/` — Expected: FAIL, `undefined: Guard`.
- [ ] **Step 3: Megvalósítás** a fenti sorrendben.
- [ ] **Step 4:** `go test -count=1 -race ./access/` — Expected: `ok`.
- [ ] **Step 5: Commit** — `access: HTTP guard with login and origin checks`

---

### Task 5: Bekötés és parancssori jelszó

**Files:**
- Modify: `main.go`
- Create: `main_test.go`

**Interfaces:**
- Consumes: `access.OpenStore`, `access.Guard`.
- Produces: `-set-password` kapcsoló; `func authPath(configPath string) string` → a `config.json` mappájában `auth.json`.

- [ ] **Step 1: Elbukó teszt** `TestSetPasswordFlag`: `go run . -config <tmp>/config.json -set-password` a `titkos jelszó` sorral a bemeneten; utána `access.OpenStore(<tmp>/auth.json).Check("titkos jelszó")` igaz. Rövid jelszóra nem nulla kilépési kód.
- [ ] **Step 2:** `go test -run SetPassword .` — Expected: FAIL, `flag provided but not defined: -set-password`.
- [ ] **Step 3: Megvalósítás.** Terminálon `term.ReadPassword` (kétszer bekérve), egyébként egy sor a bemenetről. A `front` kezelőt `guard.Wrap` csomagolja, mindkét szerver ezt kapja.
- [ ] **Step 4:** `go test -count=1 ./...` — Expected: minden `ok`.
- [ ] **Step 5: Commit** — `Protect the web interface with the access guard`

---

### Task 6: Belépőoldal, jelszó a Beállításban, dokumentáció

**Files:**
- Create: `web/static/login.html`
- Modify: `web/static/setup.html`, `README.md`, `deploy/install-linux.sh`, `docs/TERV.md`

**Interfaces:**
- Consumes: a 4. feladat három végpontja.

- [ ] **Step 1:** `login.html`: egy jelszómező és „Belépés” gomb, önmagában teljes (külső fájl nélkül, mert süti nélkül semmi más nem töltődik be). 204 → `location.href='/'`; 401 `Hibás jelszó.`; 429 `Túl sok próbálkozás, várj egy percet.`
- [ ] **Step 2:** `setup.html`: „Távoli elérés” panel. Helyi kérésnél jelszómező (kétszer), „Jelszó mentése” és „Jelszó törlése”; távoli kérésnél csak a szöveg: `A jelszó csak a Rigwayt futtató gépen állítható.`
- [ ] **Step 3:** README: a „nincs hitelesítés” korlát törlése; új szakasz a jelszóról, a `-set-password`, `-lan-gateways` kapcsolókról és arról, hogy fordított proxy mögött a kérések helyinek látszanak. `install-linux.sh`: a záró üzenet mondja, hogy más gépről előbb `rigway -set-password` kell.
- [ ] **Step 4: Böngészős próba** fej nélküli Chromiummal, dummy rádióval, külön portokon: helyben nincs belépés; a gép LAN-címén HTTPS-en belépőoldal, jó jelszóval a felület és a hang megy. Expected: nincs JavaScript-hiba.
- [ ] **Step 5: Elfogadás** (spec „Elfogadáskor ellenőrzendő”): a felhasználó telefonról próbálja jelszó nélkül és jelszóval; WSJT-X, fldigi, JTDX helyben változtatás nélkül. Utána a `docs/TERV.md` 2. szakaszának két pontja kipipálva.
- [ ] **Step 6: Commit** — `web: login page and password settings`
