# Connecting the radio and your programs

[Magyarul](../hu/connecting.md) · [Back to the README](../../../README.md)

## Cables

Rigway needs two things from the radio:

- **CAT (control):** a serial connection, built-in USB or an interface cable.
- **Sound:** a sound card connected to the radio, built into the radio or in an interface. Only needed for audio in the browser and for digital modes.

Many newer radios carry both over one USB cable. The Yaesu FT-891 has no built-in sound card: its USB cable carries CAT only, and sound needs a separate sound card interface connected to the radio's data jack.

### FT-891 menu settings

- **CAT RATE:** the same speed as on the setup page (for example 38400).
- **SSB MIC SELECT:** `REAR`, otherwise the radio ignores sound from the computer in SSB.

The manual tells you where these menus are. The level of the sound is set with the radio's menus and the computer's mixer.

## The setup page

On the first start Rigway shows the setup page. Later it is behind **Setup** in the top right corner.

![Setup page](../img/setup-en.png)

1. **Radio:** search for your model, for example `FT-891`.
2. **Connection:** pick the serial port and the speed. Radios with two ports (FT-891, FT-991A: “Enhanced” and “Standard”) use the first one for CAT: on Linux it ends in `if00`, on Windows it is the “Enhanced COM Port” in Device Manager. Leave PTT on **CAT command** unless your interface keys the radio with DTR or RTS.
3. **Sound:** pick the radio's sound card, usually called “USB Audio CODEC” or “PCM2902”, not your computer's speakers or headset.

Press **Save and connect**. The page tells you whether the radio answers.

## Operating in the browser

![Control page](../img/main-en.png)

- **Tune** with the buttons, the mouse wheel over the frequency, or by typing a value in kHz. The band buttons jump to the FT8 frequencies.
- **Transmit** by holding the PTT button or the space bar. If Rigway hears nothing from the page for 2.5 seconds (lost signal, frozen phone), it releases PTT.
- **Sound on** plays the receiver with a waterfall (0–6 kHz). Tick **Microphone when transmitting** to talk; the microphone reaches the radio only while you hold PTT. While speaking, the level should peak between −12 and −6 dBFS; adjust it with **Microphone gain**.
- On Linux with PipeWire, **Levels and gain** also sets the receive and transmit level of the radio's sound card. Rigway warns you if that card is the system's default output or another program is connected to it, because system sounds could go on air. With WSJT-X or similar running, the second warning is expected.

The page is in Hungarian for a Hungarian browser and in English otherwise; the HU/EN switch overrides this. The dark variant follows your system.

## Connecting your programs

Do not let your programs open the radio's serial port themselves: Rigway holds it. Point them at Rigway instead. Several can run at once. Their **sound** still goes directly to the radio's sound card, chosen in each program as usual.

### WSJT-X and other Hamlib programs

Settings → Radio: Rig **Hamlib NET rigctl**, Network Server `localhost:4532`, PTT method **CAT**.

### JTDX and other TCI programs

Settings → Radio: Rig **TCI Client RX1**, TCI address `localhost:50001`. Leave audio over TCI off and choose the radio's sound card for audio. Rigway's TCI covers frequency, mode and PTT.

### fldigi and other Flrig programs

In fldigi: Configure → Rig Control → **flrig**, address `127.0.0.1`, port `12345`. In Hamlib programs you can instead choose Rig **FLRig FLRig** with `localhost:12345`. If an Flrig client stays silent for 30 seconds while transmitting, Rigway releases PTT.

### Programs on another computer

By default the three ports above accept only programs on the Rigway machine, because these protocols have no password. Start Rigway with `-lan-gateways` to open them to the network; **anyone on your network can then key your radio**.

## Phone or another computer

On the Rigway machine no password is needed. Other devices can use the web page only with a password, over HTTPS.

1. On the Rigway machine set a password: **Setup → Access from your home network**, or `./rigway -set-password` on a machine without a screen.
2. On the other device open `https://<address of the Rigway machine>:8443`. Type the `https://`.
3. Accept the certificate warning once (Rigway signs its own certificate), then log in.

The login lasts 30 days. Changing the password logs everyone out.

## Phone over the internet

A phone on any network (mobile data included) can tune, change mode, listen and talk, with nothing to install. It is off until you turn it on.

1. On the Rigway machine open **Setup → Phone access over the internet** and tick **Allow phone access**. Only this machine can do that.
2. Scan the QR code with the phone's camera, or open the link there. The phone remembers the pairing.
3. For sound, press **Sound on** on the phone and allow the microphone when the browser asks. Your voice goes to the radio only while you hold PTT. Set **Microphone gain** so that the level stays between −12 and −6 dBFS while you speak.

Listening uses about **40 MB of mobile data an hour**, so turn the sound off when you do not need it; while you transmit, your voice uses about as much again. There is no sound while the screen is locked or the browser is in the background. Without the microphone permission you still hear the radio. The phone's sound needs Rigway 0.3.0 or newer and a sound card chosen on the Setup page.

**The link is a key.** Whoever has it can transmit with your radio. **New pairing** on the setup page makes a new one and logs every phone out at once.

If the phone loses the connection while transmitting, Rigway releases PTT within 3 seconds. The transmit time limit applies as usual.

### How it works, and when it does not

The phone page and a small script sit on a web hosting (by default `https://hg0mv.hu/rigway`). They only pass the two sides' first messages to each other; after that the phone talks to Rigway directly and encrypted. What the hosting sees is told on the page's *Privacy* link.

There is no relay, so **from some networks no connection can be made** (often mobile carriers or company networks with strict NAT). Try another network. If you run a TURN relay of your own, enter it under **Servers**.

### Your own server

Download `rigway-<version>-phone-page.zip` from the release page (or run `sh deploy/site.sh`) and upload its contents into a folder of a web hosting with PHP 8 and HTTPS, including the `.htaccess` file. PHP must be able to create the `data` folder there. Then give that folder's address under **Servers → Signalling server**. Change the operator named in `privacy.html` to yourself. Best give the page a domain or subdomain of its own: the phone keeps the pairing secret for the whole domain, so other pages there could read it.

Problems? See [troubleshooting](troubleshooting.md).
