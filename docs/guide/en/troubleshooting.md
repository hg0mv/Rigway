# Troubleshooting

[Magyarul](../hu/troubleshooting.md) · [Back to the README](../../../README.md)

## The radio does not answer, or “No connection”

- Is the radio on and the USB cable in?
- Is the **speed** on the setup page the same as the radio's **CAT RATE**?
- Is it the right **port**? Radios with two ports use the first one for CAT.
- Does **another program** hold the serial port? Close it, and connect that program [through Rigway](connecting.md#connecting-your-programs).
- Linux: are you in the `dialout` group? Check with `id`; after adding yourself, log out and in.
- Linux: is Hamlib installed? `rigctld --version` should print a version.

Rigway retries every 5 seconds, so you need not restart it after fixing the cause.

## No sound, or no waterfall

- Press **Sound on**: browsers play nothing before you click.
- Is the radio's sound card chosen on the setup page? `./rigway -list-audio` lists the devices Rigway sees.

## Transmitting, but no power or no modulation

- FT-891 in SSB: **SSB MIC SELECT** must be `REAR`.
- Is **Microphone when transmitting** ticked, and does the microphone level move when you speak?
- Is the transmit level too low? Use **Levels and gain** or your system's mixer.
- Digital modes: has the program (WSJT-X, …) the radio's sound card as its output?

## The microphone cannot be used

Browsers allow the microphone only on `localhost` or over HTTPS. From another device open `https://<address>:8443`, and allow the microphone when the browser asks.

## The received audio is distorted

If the page says the received signal is overdriven, turn the **receive level** down (or the radio's USB output level).

## The page does not open from a phone

- Did you type `https://` and port `8443`?
- Is a password set? Without one other devices are refused.
- A blank page or endless loading usually means a firewall. On Ubuntu, if your home network is 192.168.1.x:

```sh
sudo ufw allow from 192.168.1.0/24 to any port 8443 proto tcp
sudo ufw allow from 192.168.1.0/24 to any port 8080 proto tcp
```

If you put a reverse proxy on the same machine in front of Rigway, every request looks local and the password does not protect: the proxy must do the authentication.

## Transmission stops while the button is held

The connection between the browser and Rigway stalled for more than 2.5 seconds, usually weak Wi-Fi. Rigway releases PTT on purpose: let go and press again.

## A program cannot key the radio

Only one client transmits at a time; the PTT button shows who is transmitting. Transmissions are cut off after 3 minutes (`-max-tx`).

## Reporting a problem

[Open an issue](https://github.com/hg0mv/Rigway/issues) with the version (bottom of the page, or `rigway -version`), your system, radio model, and the lines Rigway printed in its terminal.
