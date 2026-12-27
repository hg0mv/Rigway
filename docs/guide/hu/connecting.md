# A rádió és a programok bekötése

[In English](../en/connecting.md) · [Vissza a README-hez](../../../README.hu.md)

## Kábelek

A Rigway két dolgot kér a rádiótól:

- **CAT (vezérlés):** soros kapcsolat, beépített USB-n vagy illesztőkábellel.
- **Hang:** a rádióhoz kötött hangkártya, a rádióban vagy illesztőben. Csak a böngészős hanghoz és a digitális üzemmódokhoz kell.

Sok újabb rádió mindkettőt egy USB-kábelen viszi. A Yaesu FT-891-ben nincs beépített hangkártya: az USB-kábele csak a CAT-et viszi, a hanghoz külön hangkártyás illesztő kell a rádió adatcsatlakozójára.

### FT-891 menübeállítások

- **CAT RATE:** ugyanaz a sebesség, mint a beállítás oldalon (például 38400).
- **SSB MIC SELECT:** `REAR`, különben SSB-ben a rádió nem veszi a számítógépről jövő hangot.

A menüpontok helyét a kézikönyv írja le. A hangszintet a rádió menüjében és a számítógép hangkeverőjében lehet állítani.

## A beállítás oldal

Első indításkor a Rigway a beállítás oldalt mutatja. Később a jobb felső sarokban a **Beállítás** link mögött van.

![Beállítás oldal](../img/setup-hu.png)

1. **Rádió:** keress rá a típusra, például `FT-891`.
2. **Csatlakozás:** válaszd ki a soros portot és a sebességet. A kétportos rádiók (FT-891, FT-991A: „Enhanced” és „Standard”) az elsőt használják CAT-re: Linuxon ez `if00` végű, Windowson az Eszközkezelőben az „Enhanced COM Port”. A PTT maradjon **CAT-parancs**, hacsak az illesztőd nem DTR vagy RTS vonallal kapcsol.
3. **Hang:** válaszd a rádió hangkártyáját, ez általában „USB Audio CODEC” vagy „PCM2902”, ne a számítógép hangszóróját vagy fejhallgatóját.

Nyomd meg a **Mentés és csatlakozás** gombot. Az oldal kiírja, válaszol-e a rádió.

## Kezelés böngészőben

![Vezérlőoldal](../img/main-hu.png)

- **Hangolni** a gombokkal, a frekvencia fölött egérgörgővel vagy kHz-érték beírásával lehet. A sávgombok az FT8-frekvenciákra ugranak.
- **Adni** a PTT gomb vagy a szóköz nyomva tartásával lehet. Ha a Rigway 2,5 másodpercig nem hall az oldalról (elveszett jel, lefagyott telefon), elengedi a PTT-t.
- A **Hang bekapcsolása** a vételt játssza le vízeséssel (0–6 kHz). Beszédhez pipáld be a **Mikrofon adáskor** négyzetet; a mikrofon csak addig jut a rádióba, amíg a PTT-t tartod. Beszéd közben a szint csúcsa −12 és −6 dBFS között legyen; a **Mikrofonerősítés** csúszkával állítható.
- PipeWire-t használó Linuxon a **Szintek és erősítés** résznél a rádió hangkártyájának vételi és adási szintje is állítható. A Rigway figyelmeztet, ha ez a kártya a rendszer alapértelmezett kimenete, vagy más program is rá van kötve, mert a rendszer hangjai adásba mehetnek. Futó WSJT-X mellett a második figyelmeztetés természetes.

Magyar böngészőben a felület magyar, máshol angol; a HU/EN kapcsolóval átválthatod. A sötét változat a rendszer beállítását követi.

## A programok csatlakoztatása

A programjaid ne nyissák meg közvetlenül a rádió soros portját: azt a Rigway használja. Irányítsd őket a Rigwayre; egyszerre több is futhat. A **hangot** továbbra is közvetlenül a rádió hangkártyájáról veszik, ezt mindegyikben külön válaszd ki.

### WSJT-X és más Hamlib-programok

Settings → Radio: Rig **Hamlib NET rigctl**, Network Server `localhost:4532`, PTT method **CAT**.

### JTDX és más TCI-programok

Settings → Radio: Rig **TCI Client RX1**, TCI-cím `localhost:50001`. A TCI-n átmenő hang maradjon kikapcsolva, hangnak a rádió hangkártyáját válaszd. A Rigway TCI-je a frekvenciát, az üzemmódot és a PTT-t viszi.

### fldigi és más Flrig-programok

Fldigiben: Configure → Rig Control → **flrig**, cím `127.0.0.1`, port `12345`. Hamlib-programokban választhatod a **FLRig FLRig** rádiót is `localhost:12345` címmel. Ha egy Flrig-kliens adás közben 30 másodpercig hallgat, a Rigway elengedi a PTT-t.

### Programok másik gépen

A fenti három port alapból csak a Rigway gépén futó programokat engedi, mert ezek a protokollok nem tudnak jelszót kérni. A `-lan-gateways` kapcsolóval a hálózat felé is megnyílnak; ilyenkor **a hálózatodon bárki adásba kapcsolhatja a rádiót**.

## Telefon vagy másik gép

A Rigway gépén nem kell jelszó. Más eszköz csak jelszóval, HTTPS-en érheti el a webes felületet.

1. A Rigway gépén állíts be jelszót: **Beállítás → Elérés az otthoni hálózatról**, képernyő nélküli gépen `./rigway -set-password`.
2. A másik eszközön nyisd meg a `https://<a Rigway gépének címe>:8443` címet. A `https://`-t ki kell írni.
3. A tanúsítvány-figyelmeztetést egyszer fogadd el (a Rigway maga írja alá), majd lépj be.

A belépés 30 napig érvényes. A jelszó megváltoztatása mindenkit kiléptet.

## Telefon az interneten át

Bármelyik hálózaton lévő telefon (mobilneten is) tud hangolni, üzemmódot váltani, hallgatni és beszélni, telepítés nélkül. Kikapcsolva indul.

1. A Rigway gépén nyisd meg a **Beállítás → Telefonos elérés az interneten át** részt, és pipáld be a **Telefonos elérés engedélyezése** mezőt. Ezt csak erről a gépről lehet.
2. Olvasd be a QR-kódot a telefon kamerájával, vagy nyisd meg ott a linket. A telefon megjegyzi a párosítást.
3. A hanghoz nyomd meg a telefonon a **Hang bekapcsolása** gombot, és amikor a böngésző kérdezi, engedélyezd a mikrofont. A hangod csak akkor jut a rádióba, amíg nyomva tartod a PTT-t. A **Mikrofonerősítést** úgy állítsd, hogy beszéd közben a szint −12 és −6 dBFS között legyen.

A hallgatás óránként kb. **40 MB mobiladatot** használ, ezért kapcsold ki a hangot, ha nem kell; adás közben a hangod nagyjából ugyanennyit tesz hozzá. Lezárt képernyőnél vagy háttérben lévő böngészővel nincs hang. Mikrofon-engedély nélkül is hallod a rádiót. A telefonos hanghoz a Rigway 0.3.0 vagy újabb verziója kell, és a Beállítás oldalon kiválasztott hangkártya.

**A link egy kulcs.** Akinél megvan, adhat a rádióddal. Az **Új párosítás** gomb új linket készít, és azonnal minden telefont kiléptet.

Ha a telefon adás közben elveszti a kapcsolatot, a Rigway 3 másodpercen belül elengedi a PTT-t. Az adási időkorlát itt is érvényes.

### Hogyan működik, és mikor nem

A telefonos oldal és egy kis program egy webtárhelyen van (alapból `https://hg0mv.hu/rigway`). Csak a két fél első üzeneteit adják át egymásnak; utána a telefon közvetlenül és titkosítva beszél a Rigwayjel. Hogy a tárhely mit lát, az az oldal *Adatkezelés* linkjén olvasható.

Relé nincs, ezért **egyes hálózatokról nem jön létre a kapcsolat** (gyakran szigorú NAT-os mobilszolgáltatói vagy céges hálózatok). Próbáld másik hálózatról. Ha van saját TURN-reléd, add meg a **Szerverek** alatt.

### Saját szerver

Töltsd le a kiadás oldaláról a `rigway-<verzió>-phone-page.zip` fájlt (vagy futtasd a `sh deploy/site.sh` parancsot), és töltsd fel a tartalmát egy PHP 8-as, HTTPS-es webtárhely egyik mappájába, a `.htaccess` fájllal együtt. A PHP-nak létre kell tudnia hozni ott a `data` mappát. Utána add meg a mappa címét a **Szerverek → Jelző szerver** mezőben. A `privacy.html` fájlban írd át az üzemeltetőt magadra. A legjobb, ha az oldal saját domaint vagy aldomaint kap: a telefon a párosítási titkot az egész domainhez köti, így az ott futó más oldalak is elolvashatnák.

Elakadtál? Nézd meg a [hibakeresést](troubleshooting.md).
