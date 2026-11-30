# weebs product spec

How weebs behaves, in the language of [GLOSSARY.md](../GLOSSARY.md). The reasons behind the bigger decisions live in [docs/adr/](adr/). This is a living document: change it when behaviour changes.

weebs is a non-commercial hobby project for a small group of friends: no ads, no tracking, no revenue.

## Accounts and sign-in

- Users sign in with email and password.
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

## Search and adding Titles

- Search queries the primary Catalogue (Kitsu) live. Nothing is copied into weebs until a Title is added to an Entry.
- Results show one entry per Title: Kitsu returns one hit per Season, and weebs groups them into their Title.
- Selecting a result opens the Title's page, which lists its Seasons and its Related Titles (Movies, specials, OVAs).
- From that page a Group or User adds to their Entry by choosing:
  - **All**: every Season plus every Related Title (each Related Title gets its own Entry);
  - **All seasons**: every Season, no Related Titles;
  - individual Seasons;
  - individual Related Titles. There is no "all movies" option.
- Choosing Seasons of a Title that already has an Entry adds them to that Entry rather than creating a new one (e.g. adding *Dandadan* Season 2 first and Season 1 later gives one *Dandadan* Entry).
- "All" and "All seasons" are one-off selections, not subscriptions: Seasons that appear later are not added automatically.

## Building Titles from the Catalogue

When a Title is first added to an Entry, weebs loads it from Kitsu, fills gaps (mainly Episode titles) from TMDB, and saves its own copy. Kitsu lists one entry per season and links them with typed relations; weebs assembles a Title from them as follows:

- Follow the sequel/prequel relations from the selected entry to find the Title's main chain.
- A **Season** is an episodic entry on that chain: format TV, TV_SHORT or ONA. Separately listed parts of a split season (e.g. *Attack on Titan* Final Season Part 1 and Part 2) are separate Seasons.
- Recaps and recuts (summary and alternative relations) are ignored. Where the chain forks between a Movie and a recut of it (e.g. *Mugen Train*), follow the Movie and drop the recut.
- Movies, specials and OVAs connected to the chain become **Related Titles**: a one-episode special is treated as a Movie, a multi-episode OVA as a Title with a single Season.
- Episodes are numbered from 1 within their Season. When neither source has an Episode's title, it is shown by number (E1, E2, ...).
- Filling gaps from TMDB means mapping Kitsu's Seasons onto TMDB's differently split seasons (e.g. *Frieren* Season 2 Episode 1 is TMDB S1 E29).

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

- The app shows the TMDB logo and the notice "This application uses TMDB and the TMDB APIs but is not endorsed, certified, or otherwise approved by TMDB", as TMDB's terms require (see [ADR-0003](adr/0003-kitsu-primary-tmdb-secondary-catalogue.md)).
- If TMDB watch-provider data is ever shown, it is credited to JustWatch.
