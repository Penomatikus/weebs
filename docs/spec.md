# weebs product spec

How weebs behaves, in the language of [GLOSSARY.md](../GLOSSARY.md). The reasons behind the bigger decisions live in [docs/adr/](adr/). This is a living document: change it when behaviour changes.

weebs is a non-commercial hobby project for a small group of friends: no ads, no tracking, no revenue.

## Accounts and sign-in

- Users sign in with their Username or email address (either, ignoring case) and password. A wrong password and an unknown Username or email get the same answer, so sign-in doesn't reveal who has an account.
- A sign-in lasts 30 days on that device. Signing out only signs out that device.
- Local dev builds have an extra account, **admin** / **password**, for trying weebs out. It breaks the sign-up rules on purpose and never exists in a deployed weebs.
- Signing up is only possible through an Invite Link. Opening a valid one while signed out shows a sign-up page asking for a Username, an email address and the password twice. Sign-up is refused if the Username is taken (case-insensitively), the email address already has an account, or the passwords don't match.
- A Username is 3 to 20 characters long and uses only letters, digits, `_` and `-`. A password is at least 10 characters long, with no other rules. A Group Invite Link makes the new User a Member straight away; someone who already has an account signs in instead and then joins.
- A Username can't be changed, and a deleted User's Username can never be taken by anyone else. Users see each other only by Username, never by email address.
- **Forgot password**: the User enters their email address. If an account exists for it, weebs emails a link to the password reset page; if not, nothing is sent. Either way the User sees the same info box: "If an account exists for this email, a reset link has been sent."
- On the reset page the User enters the new password twice; if they match, the password is changed, the User is signed out everywhere, and they are forwarded to the sign-in page.
- A reset link works once and expires after 60 minutes. Asking for a new one makes earlier links stop working. The reset email is always sent, whether or not the User has opted in to email notifications.

## Profile and settings

- A Profile shows a User's Username and Favourites, nothing more. Anyone who shares a Group with the User can open it.
- The settings page is only reachable from the User's own Profile. It offers:
  - **Favourites**: add a Title by searching the Catalogue, remove one, or change their order. There is no limit on how many.
  - **Change password**: current password, then the new password twice. Nothing changes if the current password is wrong or the new ones don't match. On success, every other device is signed out.
  - **Change email**: current email, then the new email twice. weebs sends a confirmation link to the new address; the email is only changed when that link is clicked. The link works once, for 60 minutes, and stops working when another change is requested or the new address has been taken in the meantime. Until then the User signs in with the old address. Once the change is confirmed, every other device is signed out and the old address gets a notice that the email was changed. These emails are always sent, whether or not the User has opted in to email notifications.
- Adding a Favourite stores the Title in weebs' copy of the Catalogue, like adding it to an Entry, so Profiles still show it when the Catalogue is down; it is refreshed weekly but never triggers notifications.

## Groups and Invite Links

- Any User can create a Group and is its first Member. A Group's name has 1 to 40 characters; any Member can rename it, as there is no owner (see [ADR-0002](adr/0002-groups-have-no-owner.md)).
- The Groups page lists the User's Groups with their number of Members; a Group's page shows its Members, its Entries by Status, and lets any Member create an Invite Link or leave. Leaving asks first, and warns the last Member that the Group will be deleted with its Entries.
- Any Member creates Invite Links to their Group; any User creates sign-up links that join no Group (on the Groups page). A link is shown once, with a copy button, and works once, for a week.
- Opening a link shows who invites to which Group. Signed out, it offers the sign-up form or signing in first, which comes back to the link; signed in, a "Beitreten" button. A signed-in User opening a sign-up link is told they already have an account; one who is already a Member is told so, and the link stays unused.
- Pages need signing in, except signing in and Invite Links; after signing in the User returns to the page they asked for.

## Language

- weebs is in German: every page, button and message. Users are addressed informally (du).
- A Title is shown by its German name from TMDB (e.g. *Frieren - Nach dem Ende der Reise*), else by its English name from Kitsu (e.g. *Demon Slayer: Kimetsu no Yaiba*), else by its Kitsu name, which is usually romaji. When the shown name differs from the Kitsu name, the Kitsu name is shown beneath it. Movies are looked up among TMDB's movies, everything else among its TV shows, by Kitsu name and start date as described under "Building Titles from the Catalogue".
- Each Season and Movie links to a search for its soundtrack on Spotify, Apple Music and YouTube Music ("<name> Soundtrack"; for Seasons TMDB only names "Staffel 1", the Title's name). weebs has no soundtrack data of its own, so these open the services' search, not the album.
- Seasons and Related Titles on a Title's page show Kitsu's English name, else its Kitsu name: TMDB's seasons don't line up with weebs' Seasons, so they have no German names of their own.
- Episode titles are German where TMDB has them (see below).
- Runtimes are shown in minutes up to an hour and in hours and minutes beyond: "24min", "1h 25min", "2h".
- Plot summaries are only shown in German, from TMDB: a Movie has its movie's summary, a Season the summary of the TMDB season it matches (see below). Kitsu's summaries are English and are not shown, so without TMDB there are none.
- Kitsu knows English, romaji and Japanese names but not German ones; German names are only found through TMDB's search. *Nach dem Ende der Reise* finds Frieren, but as a Title built from TMDB alone (see Search).
- The TMDB notice (see Attribution) stays in English, word for word.

## Search and adding Titles

- Search queries the primary Catalogue (Kitsu) live, and at the same time TMDB for animated shows and movies in any language. Nothing is copied into weebs until a Title is added to an Entry.
- Both search fuzzily, so a hit is only shown when every word of the query occurs in one of its names (German, English, romaji, Japanese and other languages, abbreviations), ignoring case, accents, spaces and punctuation: *windbreaker* finds *Wind Breaker*, *attack titan* finds *Attack on Titan*, and *bass x machina* no longer shows Kitsu's *Terrace House x Craft Boss*.
- When a search finds nothing, it asks "Meintest du …?" with up to three names of popular anime the query is most like, each a link that searches for it: *tokio gul* suggests *Tokyo Ghoul* and *Tokyo Ghoul:re*. weebs compares against every name (romaji, English, Japanese, abbreviations) of Kitsu's 5,000 most popular anime, kept in its database and fetched again when older than a day (and at startup when missing or stale). A name is suggested when at most about 40 % of the query's letters need changing to find it within the name; queries under four letters and digits get no suggestions. Neither Kitsu nor TMDB can suggest names themselves.
- TMDB hits that are the TMDB listing of a Kitsu result (same TMDB show or movie, or the same name, Japanese names included) are left out. The rest, anime Kitsu doesn't list (e.g. *Bass X Machina*), follow Kitsu's results, labelled "Serie" or "Film" as their season count is unknown (see [ADR-0005](adr/0005-tmdb-titles-kitsu-does-not-list.md)).
- Results show one entry per Title: Kitsu returns one hit per Season, and weebs groups them into their Title (by following each hit's sequel/prequel chain), shown where its best hit ranked. Movies, specials and OVAs are Titles of their own, so they stay separate results even when they belong with a Title.
- Selecting a result opens the Title's page, which lists its Seasons (with their Episodes) and its Related Titles (Movies, specials, OVAs). Until the Title is in an Entry, the page is built live from Kitsu with gaps filled from TMDB; if TMDB is unavailable, it shows what Kitsu has.
- A Title only TMDB lists is built from TMDB alone: its German name (else its original one), summary and runtime, TMDB's own seasons as its Seasons with their Episodes numbered from 1, and no Related Titles. Where it streams in Germany (flat rate, free or with ads; plans and channels of a service already listed, such as "Netflix Standard with Ads", are folded into it) comes from TMDB's watch providers, credited "Daten von JustWatch".
- The start page shows, under the search, up to six tiles of the Titles the User opened most recently ("Zuletzt angesehen"), newest first: one row of six on wide screens, two rows of three on phones. A Title counts once its page shows it; the page being preloaded while the pointer rests on a link doesn't count. Opening a Title again moves it to the front; opening any Season of a Title counts for the Title. They are kept per User in weebs' database with the name and cover as they were when opened, so they follow the User across devices.
- Search and Title pages are only for signed-in Users.
- The start page, before anything is searched, has a slowly moving background of cover art from the most popular anime in Kitsu (its popularity ranking, about 40 entries). weebs fetches that list at most once a day and keeps the last one when Kitsu is unavailable; without any list, the page has no background. Users who ask their system for reduced motion get it standing still.
- From that page a Group or User adds to their Entry by choosing:
  - **All**: every Season plus every Related Title (each Related Title gets its own Entry);
  - **All seasons**: every Season, no Related Titles;
  - individual Seasons;
  - individual Related Titles. There is no "all movies" option.
- Choosing Seasons of a Title that already has an Entry adds them to that Entry rather than creating a new one (e.g. adding *Dandadan* Season 2 first and Season 1 later gives one *Dandadan* Entry).
- "All" and "All seasons" are one-off selections, not subscriptions: Seasons that appear later are not added automatically.
- On the Title page a "Hinzufügen" button with a plus sign in the header, under the name and chips (on phones across the width), opens a dialog for this, so the Seasons come right after the top of the page. In it the User ticks Seasons (a Movie: "Den Film") and Related Titles; "Alle Staffeln" and "Alles, mit verwandten Titeln" tick them all at once. Each one shows which lists, Meine Liste or the User's Groups, already have it, and the dialog links to the Title's Entries. "Auswahl hinzufügen zu …" then asks which list to add to, saying for each list how much of the selection it already has.
- Adding stores weebs' copy of each Title added. From then on its Title page and Entries show that copy (see [ADR-0001](adr/0001-server-side-copy-of-catalogue.md)); until Refresh exists, a copy doesn't change.

## Entries

- "Meine Liste" lists the User's Personal Entries by Status; a Group's page lists its Group Entries the same way. Statuses read Geplant, Am Schauen, Abgeschlossen, Pausiert, Abgebrochen. A new Entry is Geplant.
- An Entry's page shows its Title, Status, settings and the Seasons it covers. Members change their Group's Entries and Users their own Personal Entries; Group-mates who may see a Personal Entry see it read-only.
- Settings: a Group Entry's Hidden Scores, on by default and switchable only while Geplant (never on for a Movie, whose Scores are never hidden); a Personal Entry's Private, which hides it from the User's Groups.
- Any Season but the last can be taken out; to drop the last one, delete the Entry. Once ticking and scoring exist, only Seasons nobody has ticked or scored can be taken out.
- A Group Entry can be deleted only while Geplant, after that only Abgebrochen; a Personal Entry can be deleted at any time.

## Building Titles from the Catalogue

When a Title is first added to an Entry, weebs loads it from Kitsu, fills gaps (mainly Episode titles) from TMDB, and saves its own copy. Kitsu lists one entry per season and links them with typed relations; weebs assembles a Title from them as follows:

- Kitsu's entry subtypes are TV, ONA, OVA, movie, special and music.
- What the selected entry is decides the kind of Title: a TV or ONA entry gives a Title with Seasons; a movie, or a one-episode special or OVA, gives a Movie; a multi-episode special or OVA gives a Title with a single Season (itself). A music video is not a Title.
- For a TV or ONA entry, follow the sequel/prequel relations from it to find the Title's chain. The chain can pass through movies and specials (e.g. *Demon Slayer* Season 1 → *Mugen Train* movie → Entertainment District arc), so it is followed through them. Selecting any Season of a Title gives the same Title, known by its first Season.
- A **Season** is a TV or ONA entry on the chain, ordered by start date. Kitsu lists the parts of a split season as entries of their own; a Season named like the Season before it plus a part ("… Part 2", "Part II", "2nd Cour", "Cour 2"; the first may end in "Part 1") is merged into it as its later part. *Attack on Titan* Season 3 Part 2 becomes the second part of Season 3 (Episodes 13–22), so the Title has 4 Seasons instead of 6. The merged Season keeps its first part's id, name (without "Part 1"), start date and cover; its Episodes are numbered on across the parts and show their part in a "Season Part" column ("Part 1", "Part 2"; *Part* stays English, as German speakers know it). It streams wherever any part does, through each service's first link. Parts are recognised by name only, so splits Kitsu names differently (e.g. by arc) stay separate Seasons. Announced Seasons (e.g. *Dandadan* Season 3) are included, with no Episodes until Kitsu lists some.
- Recuts are dropped: a chain entry that is an alternative version of another chain entry that started earlier. This keeps the *Mugen Train* movie and drops its later 7-episode TV recut.
- **Related Titles** are the movies, specials and OVAs on the chain (e.g. *Attack on Titan*'s one-episode "Final Chapters" specials) or linked to it as a side story, spinoff or "other", ordered by start date. Each is a Movie if it is a movie or has one episode, otherwise a Title with a single Season. Recaps (summary), alternative versions and settings, character crossovers (mostly adverts), music videos and TV or ONA series off the chain (e.g. *Attack on Titan: Junior High*) are not Related Titles.
- Episodes are numbered from 1 within their Season, up to the larger of Kitsu's episode count and the last Episode Kitsu has a title or air date for. Kitsu also lists blank placeholders for Episodes that haven't aired, sometimes hundreds (e.g. *One Piece*); those are left out. When neither source has an Episode's title, it is shown by number (Folge 1, Folge 2, ...).
- Filling gaps from TMDB means mapping Kitsu's Seasons onto TMDB's differently split seasons (e.g. *Frieren* Season 2 Episode 1 is TMDB S1 E29; *Attack on Titan* Final Season Parts 1 and 2 are one TMDB season; TMDB keeps *Demon Slayer*'s dropped TV recut as a season of its own). It works as follows:
  - weebs finds the TMDB show by searching for the Title's Kitsu name and taking the result whose first episode aired within a day of the first Season's start. If none does, the Title is built from Kitsu alone rather than risk filling it from the wrong show (a remake or live-action adaptation of the same name).
  - TMDB's regular seasons are read as one run of episodes in order; its specials (season 0) are not used.
  - Each Season starts at the first TMDB episode that aired within a day of the Season's start or of its first Episode (the two sources often date the same broadcast a day apart), and its Episodes map onto TMDB's in order from there, up to where the next Season starts. A Season with no such episode, e.g. an announced one, gets nothing from TMDB.
  - TMDB is asked in German. Its Episode titles win over Kitsu's (which are mostly English); Kitsu's are used where TMDB has none. For air dates TMDB only fills what Kitsu lacks. TMDB's stand-in titles ("Episode 12", "Folge 12") don't count as titles.
  - A Season's summary is that of the TMDB season it matches: its own Episodes (as many as Kitsu counts) start at that TMDB season's first episode and stay within it. *Frieren* Season 1 matches TMDB S1, Season 2 (TMDB S1 E29 onwards) matches none; *Demon Slayer* Season 1 still matches S1 although TMDB's recut season follows. A TMDB season summary identical to an earlier season's is a copy (TMDB has some, e.g. *Demon Slayer* Hashira Training) and is not used. A Title's only Season (e.g. *One Piece*, spanning 23 TMDB seasons) falls back to the TV show's summary.
  - Each Episode's runtime is TMDB's, else Kitsu's for that episode. A Season's episode runtime is the median of its TMDB episodes' runtimes (so a double-length premiere doesn't count), else Kitsu's episode length. A Movie's runtime is TMDB's, else Kitsu's; its summary is TMDB's.
  - When Kitsu knows a Season's episode count, TMDB never changes it. When it doesn't (a Season still airing, e.g. *One Piece*), the Season also gets the Episodes TMDB lists after Kitsu's last known one, up to where the next Season starts.

## Refresh

- An automatic Refresh runs weekly for every Title in an Entry or a Favourite, regardless of when it was last refreshed.
- Any User with an Entry for the Title can ask for a Refresh. If the last Refresh (manual or automatic) was less than 6 hours ago, weebs doesn't call the Catalogue and tells the User nothing new is out yet.
- Every Refresh records when it ran.
- A Refresh only adds Episodes and Seasons and updates details. It never removes an Episode someone has Watched or scored; changes it can't reconcile are left as they were and flagged.

## Notifications

- When a Refresh finds new Episodes or Seasons, everyone with an Entry for that Title that isn't Dropped is notified.
- Inside a Group, news about its Group Entries' Titles (e.g. new *One Piece* Episodes) is shown in an info box.
- Channels:
  - in-app: always on;
  - email: opt-in per User;
  - push: opt-in per User, only when weebs is installed as a web app on iPhone or Android.

## Watching and scoring

- Once a User has ticked the last Episode of a Season, a **Finish** button appears; Finishing unlocks their Season Scores.
- Peeking at hidden Scores shows a spoiler warning first, saying it may spoil the experience; the User can hide the Scores again afterwards.
- Hidden Scores is only offered for Group Entries. A Personal Entry's Scores are visible to everyone who can see the Entry.
- Setting a Group Entry to Completed reveals all its Scores for good: ones given later are visible straight away, even if the Status changes again. A Group Entry that never gets a Checkpoint keeps its Scores hidden until then, apart from Peeks.
- When a Group is deleted, its Group Entries and their Scores are deleted with it. Watched Episodes and Finished Seasons that were mirrored into Personal Entries stay there.

## Attribution

- The footer says weebs is "Ermöglicht durch" TMDB and Kitsu, with their logos linking to their sites, smaller than weebs' own logo, and the notice "This application uses TMDB and the TMDB APIs but is not endorsed, certified, or otherwise approved by TMDB", as TMDB's terms require (see [ADR-0003](adr/0003-kitsu-primary-tmdb-secondary-catalogue.md)). Kitsu's wordmark is light grey for dark backgrounds; in the light theme it is shown in Kitsu's dark purple.
- Streaming services from TMDB's watch providers are credited "Daten von JustWatch", linking to JustWatch, wherever they are shown.
