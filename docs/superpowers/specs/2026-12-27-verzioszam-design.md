# Verziószám – rövid terv

2026-12-27. Jóváhagyva.

## Cél

Egy hibabejelentésből kiderüljön, melyik Rigway fut. Első nyilvános kiadás: `0.1.0`.

## Döntés

A szám a forrásban áll (`version` csomag), mellé a Go által beírt commit
azonosító kerül: `0.1.0 (bbca969)`, nem commitolt módosításokkal
`0.1.0 (bbca969-dirty)`. Git-adat nélkül (pl. letöltött forrás) csak `0.1.0`.

Elvetve: a szám beírása fordításkor a git címkéből (`-ldflags`) – a sima
`go build` üres verziót adna.

## Hol látszik

- `./rigway -version`, és a napló első sora.
- `GET /api/info` `version` mezője (belépés szükséges).
- A vezérlő és a beállítás oldal alján. A belépőoldalon nem.

A TCI és Flrig protokollverziói nem változnak. Git címke a kiadáskor készül.

## Feladatok

1. `version` csomag, `-version`, naplósor – teszttel.
2. `/api/info` és a két oldal alja – teszttel; README.
