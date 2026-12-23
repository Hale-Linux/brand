# Hale: visual identity

A *hale* is the ring of light around the moon or the sun. That ring is the whole identity: the
logo, the boot screen, the login, the wallpaper and the state of the assistant are the same ring.

`tokens.json` holds every colour, size and time. No other repository may invent its own.
`make install DESTDIR=…` installs the fonts, the logo, the wallpapers and the sounds.

## The five rules

1. **One line.** A horizontal line, the horizon, carries what is active. The ring rests on it.
   The command field, the running apps, an open sheet and the main action of a page stand on it.
2. **Weight speaks.** Thin is at rest, heavy has the focus or is working, a gap waits for you,
   a break has failed. This holds for the ring and for every line.
3. **Ring and word together.** The ring never appears as a state without its word:

   | state     | ring                                                    | Turkish          | English          |
   |-----------|---------------------------------------------------------|------------------|------------------|
   | `idle`    | thin and closed                                         | Hazır            | Ready            |
   | `working` | 150° of it grows heavier inward and travels clockwise   | Çalışıyor        | Working          |
   | `waiting` | open: one clean 60° gap, facing up and right (−40°)     | Onayını bekliyor | Waiting for you  |
   | `failed`  | cut at −18°, the halves slipped past each other         | Olmadı           | Didn't work      |

4. **Coloured text can be clicked, boxed text is a key on the keyboard.** A box is never a button.
   The one main action of a page is a filled block (`action` / `onAction`) standing on the line.
5. **One radius: 5.** Rings are circles, everything else has that corner. No pills, no cards inside
   cards, no shadow except under windows and sheets, no gradient except in the sky.

## Night and day

There is one layout and two moods. Night is the default: a dark sky, an ivory ring lit unevenly by
thin cloud, like an eclipse. Day is a pale morning sky with a bronze ring. The desktop changes with
the time of day; a user can fix either one. Text must reach 4.5:1 and rings 3:1 against what is
behind them, in both.

`approval` is a third palette used by exactly one screen: the one outside the desktop where a person
approves what the assistant asked for. It is solid bronze so it can never be mistaken for a window.

## Type

Headings: Schibsted Grotesk 600 (500 above 60 px), sentence case, slightly tight. Text: Inter
400/500/600 with tabular figures. Code, paths and the terminal: JetBrains Mono. Sizes come from
`type`; there are no others. No capitals-only labels.

## Words

Turkish and English are written separately, not translated word for word. Say what happens, in the
order it happens: “Kart uyumayacak, bağlantı düşmeyecek”. A button says what it does (“Yeniden
başlat”, never “Tamam”). An error says what did not happen, why, and what to do next. No exclamation
marks, no “lütfen”, no jokes, no names of internal parts (say “sistem”, not “haled”).

## Motion

Things move only to show a change: a sheet rises from the line (220 ms), the ring closes while a key
is held (2 s), the heavy part travels while work is going on (3.6 s per turn). Nothing moves at rest,
and nothing moves when the system asks for reduced motion.
