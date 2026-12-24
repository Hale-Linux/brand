# Hale: visual identity

A *hale* is the ring of light around the moon or the sun. That ring is the whole identity: the
logo, the boot screen, the login, the wallpaper and the state of the assistant are the same ring.

`tokens.json` holds every colour, size and time. No other repository may invent its own. Everything
else here is made from it by one Go program, `hale-brand`.

    make build                  icon themes and plain skies, into build/
    make check                  formatting, lint, tests; also tells whether generated files are up to date
    make generate               logo, contact sheets, sounds, wallpapers (needs cjxl and oggenc)
    make install DESTDIR=…      copies

| installed below `/usr/share`                 | what                                                        |
|----------------------------------------------|-------------------------------------------------------------|
| `hale/tokens.json`                           | the tokens                                                  |
| `hale/logo/`                                 | mark, wordmark and both together as SVG; night, day, one colour |
| `hale/sky/{night,day}.png`                   | the sky without the ring, for screens that draw their own   |
| `hale/avatars/`                              | 16 pictures a person can choose for themselves, 512x512, and `index.json` with their order and names |
| `icons/hicolor/…/hale.*`, `pixmaps/`         | the logo under the names desktops look for (`LOGO=hale`)    |
| `icons/Hale`, `icons/Hale-dark`              | icon themes for day and night, on top of Breeze             |
| `icons/Hale-line`, `icons/Hale-line-dark`    | the same with lines for the programs of others as well      |
| `sounds/Hale`                                | sound theme                                                 |
| `wallpapers/Hale`, `wallpapers/HaleSky`      | wallpapers with a day and a night version; the second without the ring |
| `wallpapers/Hale{Eclipse,Sea,Ridges,Trails,Frost}` | five more pictures to choose from, each by night and by day |
| `fonts/schibsted-grotesk`                    | the font of the headings                                    |

Go programs can import `brand` (tokens, contrast), `brand/ring` (the ring in all its states),
`brand/draw` (paths to pixels), `brand/typeset` (text to paths) and `brand/sky`.

## The five rules

1. **One line.** What has the whole screen for itself (installer, login, lock screen, the question for
   the password) has a horizontal line, the horizon. The ring rests on it, the main action of the page
   stands on it, and sheets rise from it. On the desktop the strip is that line: everything on it has
   its middle at one height, and a short mark below an app says that it is open. There a sheet lies
   free, 8 px from the strip and from the edges of the screen.
2. **Weight speaks.** Thin is at rest, heavy has the focus or is working, a gap waits for you,
   a break has failed. This holds for the ring and for every line.
3. **Ring and word together.** The ring never appears as a state without its word:

   | state     | ring                                                    | Turkish          | English          |
   |-----------|---------------------------------------------------------|------------------|------------------|
   | `idle`    | thin and closed                                         | Hazır            | Ready            |
   | `working` | 150° of it grows heavier inward and travels clockwise   | Çalışıyor        | Working          |
   | `waiting` | open: one clean 60° gap, facing up and right (−40°)     | Onayını bekliyor | Waiting for you  |
   | `failed`  | cut at −18°, the halves slipped past each other         | Olmadı           | Didn't work      |

4. **What can be pressed says so.** Among words it is coloured text. A button has a ground: a faint one
   on the desktop, a thin frame in windows. The one main action of a page is a filled block (`action` /
   `onAction`), round on all sides, or standing on the horizon where there is one. A box with a heavy
   lower edge is a key on the keyboard, never a button.
5. **The larger, the rounder.** Rings are circles. A key, a tick box and a small picture have the corner
   `radius`, 5. What can be pressed has 8 in windows and 10 on the desktop, a sheet of the desktop 14.
   These follow when a person's design changes `radius`; with 0 nothing has round corners. What stands
   on the horizon is round at the top only. No cards inside cards, no shadow except under windows and
   sheets, no gradient except in the sky, in light along a line, and behind the words of a strip one can
   see through.

## Night and day

There is one layout and two moods. Night is the default: a dark sky, an ivory ring lit unevenly by
thin cloud, like an eclipse. Day is a pale morning sky with a bronze ring. It stays night until a
person chooses day, or to have it change with the time of day: in the installer, or later in Hale
Center. Text must reach 4.5:1 and rings 3:1 against what is behind them, in both.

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

## Icons

Lines of 1.5 px at 22 px with round ends, on a grid of 24. Lines take the text colour; the accent
marks the one part that explains the icon, and folders. Weak lines are the unused part (signal bars)
or the thing that is switched off. A failure is the broken ring, a question the open one. The
drawings are in `internal/icons/*.txt`, one line each; `sheets/` shows them all.

Programs of other people keep the icon their makers gave them: `Hale` and `Hale-dark` have none for
them, so the one of the program or of Breeze is shown. They draw places, files, devices, actions,
states, settings, the parts of the desktop and Hale's own programs. Whoever wants lines everywhere
chooses `Hale-line` or `Hale-line-dark`; these add the programs of others (`[Lines]` in `names.txt`)
to all that the normal ones hold. They cannot inherit it: for `edit-copy-symbolic` KDE would take the
file of that name from Breeze before it tries `edit-copy` in `Hale`. KDE also tries shorter names inside a theme
before it asks the next one, so `preferences-system` would answer for `preferences-system-time`; the
tests see to it that neither pair hides an icon this way and that each program has an icon somewhere.

## Sounds

One small bell, struck softly: once for news, twice and left open for a question, twice and coming
home when something is done, held by hand when it failed. All tones belong to one family. The
levels are matched: 7 dB below KDE's own sounds, the volume step far below that.

## Motion

Things move only to show a change: a sheet rises from the horizon or comes a little way out of the
strip (220 ms), the ring closes while a key is held (2 s), the heavy part travels while work is going on
(3.6 s per turn; the great ring of the desktop takes eight times as long), and a light runs along the
lower edge of the field meanwhile. Nothing moves at rest, and nothing moves when the system asks for
reduced motion.

## Licence

GPL-3.0-or-later, see `LICENSE`. The artwork (logo, icons, wallpapers, sounds) is under CC BY-SA 4.0, see `LICENSE-ARTWORK`; the fonts keep their own licence.
