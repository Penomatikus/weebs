# Titles Kitsu doesn't list come from TMDB alone

Amends [ADR-0003](0003-kitsu-primary-tmdb-secondary-catalogue.md). Kitsu stays the primary Catalogue, but search also asks TMDB for animated shows and movies, and those Kitsu doesn't list (e.g. *Bass X Machina*, an English-language series) become Titles built from TMDB alone. A User asked for them by name; Kitsu, an anime database, will never list Western animation, and it lags behind on brand-new shows.

Such a Title is known by a TMDB id ("tmdb-tv-314271", "tmdb-movie-…"), which can't clash with Kitsu's numeric ids. Its Seasons are TMDB's own seasons, so for these Titles a Season is whatever TMDB calls one: the trade-off ADR-0003 rejected for Titles in general, accepted here because there is no per-season source to map them onto. They have no Related Titles. Their streaming services come from TMDB's watch providers, which TMDB has from JustWatch; JustWatch is credited wherever they are shown.

## Considered Options

- **Fall back to TMDB only when Kitsu finds nothing**: Kitsu's search is fuzzy and always returns something ("Terrace House x Craft Boss" for "bass x machina"), so this would never trigger.
- **Japanese animation only**: would keep weebs anime-only, but not find the series that prompted this.

## Consequences

- Every search makes two extra TMDB requests. A TMDB hit is dropped when it is the listing of a Kitsu result, by TMDB id (the name and date match used to name Titles in German) or by name, including Kitsu's Japanese names; otherwise the same anime would show twice.
- Some duplicates remain where the two disagree on both name and date, e.g. compilation films TMDB dates by their German release.
- Search also finds German names now, through TMDB; such hits open a TMDB-only Title page even when Kitsu lists the anime.
- Refresh and Entries must handle both kinds of Title id once they are built.
