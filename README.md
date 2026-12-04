# Movie Personalizer

Real-time movie and TV recommendation engine. The feed changes right after every like or hide, with no nightly batch jobs.

![Personalized feed with cosine similarity match scores](docs/Screenshot.png)

Each recommendation shows how close it is to your taste profile (cosine similarity) and which film you liked that it resembles most.

- **Go + Echo** REST API, background worker, ingest command
- **PostgreSQL + pgvector** (via GORM) for accounts, favorites, event history and the embedding index
- **Redis** for per-user taste vectors, seen/shown sets, trending and the event stream
- **Ollama** (`nomic-embed-text`, 768 dimensions) turns film descriptions into vectors
- **TMDB API** is the only content source

This product uses the TMDB API but is not endorsed or certified by TMDB.

## How it works

### Architecture

```mermaid
flowchart LR
    subgraph client["Client"]
        UI["Browser<br/>static pages"]
    end

    subgraph backend["Go services"]
        API["API"]
        WRK["Worker"]
        ING["Ingest"]
    end

    subgraph stores["Data stores"]
        PG[("PostgreSQL + pgvector<br/>accounts, favorites,<br/>events, embeddings")]
        RD[("Redis<br/>profile vectors, seen/shown,<br/>trending, event stream, cache")]
    end

    subgraph external["External services"]
        TMDB["TMDB API<br/>film metadata"]
        OL["Ollama<br/>text to vector"]
    end

    UI -- "1 · HTTP + JSON, Bearer JWT" --> API
    API -- "2 · SQL and vector KNN search" --> PG
    API -- "3 · profile, seen/shown, cache, publish event" --> RD
    API -- "4 · film details on cache miss" --> TMDB
    WRK -- "5 · consume events, update trending" --> RD
    WRK -- "6 · persist event history" --> PG
    ING -- "7 · fetch descriptions" --> TMDB
    ING -- "8 · embed text" --> OL
    ING -- "9 · store vectors" --> PG
```

| # | Link | What it does |
|---|---|---|
| 1 | Browser to API | The pages call the REST API over HTTP with JSON bodies. Every protected route carries the access token in the `Authorization` header. |
| 2 | API to PostgreSQL | Reads and writes accounts, sessions, favorites. Runs the nearest-neighbour search over `embeddings` to find films close to your profile. |
| 3 | API to Redis | Reads and updates your profile vector and seen/shown sets, reads the trending list and the TMDB cache, and publishes each click to the event stream. This is what makes the feed react immediately. |
| 4 | API to TMDB | Fetches title, poster, genres and rating, only when the film is not already cached in Redis (24 hours). |
| 5 | Worker to Redis | Reads queued events from the stream (consumer group, acknowledged after success) and adds them to the hourly trending buckets. |
| 6 | Worker to PostgreSQL | Stores every event in the `events` table, the permanent history used to rebuild a lost profile. |
| 7 | Ingest to TMDB | Downloads title, tagline, genres, keywords and overview for the films you choose to import. |
| 8 | Ingest to Ollama | Sends that text to the embedding model and receives a 768-number vector. |
| 9 | Ingest to PostgreSQL | Saves the vector in `embeddings`. Unchanged films are skipped by content hash. |

Links 1 to 4 are the request path. Links 5 and 6 run in the background after the response was already sent. Links 7 to 9 only run when you start an import.

The browser talks to the API over plain HTTP and JSON. The pages in `web/static` are served by the API itself, so they must be opened through `http://localhost:8080`, not from the file system. Protected routes need `Authorization: Bearer <access token>`.

Three processes share the same Postgres and Redis:

| Process | Command | Job |
|---|---|---|
| API | `make run` | auth, feed, catalog, favorites, events, static pages |
| Worker | `make worker` | reads the event stream, writes the event history to Postgres, updates trending |
| Ingest | `make ingest` | one-shot import: TMDB descriptions to embeddings in Postgres |

### Why vectors

A recommender needs to answer "what is similar to what this person liked?". Keyword matching or genre filters are too coarse: two films can share no genre and still feel alike.

An **embedding model** converts text into a list of 768 numbers so that texts with similar meaning land close together. For every film or series the ingest command builds a text from its title, tagline, genres, keywords and overview, embeds it with `nomic-embed-text`, and stores the vector in the `embeddings` table. "Similar" then becomes a geometric question: which vectors are nearest.

The recommender is **content-based**. It looks only at what a title is about, never at other users' behavior. It needs no ratings from other people to work, but it also cannot tell you that something is good or popular.

### Cosine similarity

Closeness is measured as the cosine of the angle between two vectors:

```
cos(a, b) = (a · b) / (|a| · |b|)
```

It ranges from -1 to 1 and ignores vector length, so only direction (meaning) counts. pgvector computes it with the `<=>` operator (cosine distance, `1 - cos`), and an **HNSW index** (`vector_cosine_ops`) makes nearest-neighbour search fast without scanning every row.

The percentage on a card is the raw cosine similarity of that title and your profile, so `0.850` is shown as `85% match`. It is not a probability and it is not scaled against other items. Text embeddings rarely produce very low values, so expect scores mostly between 55% and 90%. The `i` icon on each card explains this.

### Your taste profile

Every user has one **profile vector**: a running summary of what they like. Each event moves it toward or away from the film it concerns:

| Event | Weight |
|---|---|
| like | +1.0 |
| view (poster opened) | +0.25 |
| hide (dislike) | -0.5 |

```
profile = normalize( 0.9 · profile + weight · film_vector )
```

The factor `0.9` is a decay, so older taste fades and recent clicks matter most. The profile is updated the moment the event arrives, which is why the feed reacts immediately. It is a single vector, so someone with very different tastes (horror and romantic comedies) ends up with a profile somewhere between them.

### Building the feed

1. **Candidates**: an approximate nearest-neighbour query in pgvector around the profile vector returns up to 400 titles.
2. **Filtering**: titles you already liked, hid, viewed or were recently shown are removed using Redis sets.
3. **Diversification**: **Maximal Marginal Relevance** (λ = 0.7) picks the final list. Each pick balances closeness to your profile against similarity to what is already selected, so you do not get ten near-identical films.
4. **Fill**: if fewer than the requested number remain, the list is padded with trending and random titles.
5. **Explanation**: for every picked title the service finds your closest liked film (among your 40 most recent likes) and shows "Because you liked X" when the similarity is at least 0.6.
6. **Details**: titles, posters and genres are loaded from TMDB through the Redis cache.

A new user with no profile gets **cold start**: trending titles plus a random sample of the index. Items from trending or the random fill have no match score, since they are not chosen by the profile.

### Why Redis

Postgres is the source of truth; Redis holds data that changes on every click or must be read very fast:

| Key | Type | Purpose | TTL |
|---|---|---|---|
| `account:vec:<id>` | string (binary float32) | the profile vector, updated optimistically with `WATCH` so concurrent clicks do not overwrite each other | 90 days |
| `account:seen:<id>` | set | titles the user already acted on, excluded from the feed | 90 days |
| `account:shown:<id>` | set | titles already served, so a refresh does not repeat them | 6 hours |
| `events:stream` | stream | events handed to the worker through a consumer group with acknowledgement and reclaim of stale messages | capped at 100k entries |
| `trending:<hour>` | sorted set | per-hour popularity buckets, merged with a 0.9 decay per hour | 48 hours |
| `trending:current` | sorted set | merged trending result, cached | 1 minute |
| `media:<type>:<id>` | JSON | TMDB details cache | 24 hours |

Redis is treated as a cache. If a profile vector is missing it is rebuilt from the `events` table.

### Event flow

```
POST /events or PUT /favorites/{type}/{id}
   1. read the film embedding from Postgres
   2. blend it into the profile vector in Redis
   3. add the film to the seen set
   4. publish the event to the Redis Stream      (steps are rolled back if one fails)
   -> 202 Accepted, the next GET /feed already uses the new profile

worker (asynchronously)
   5. insert the event into Postgres (idempotent by event id)
   6. add to the trending bucket, acknowledge the stream message
```

The request does not wait for Postgres to store the event, which keeps clicks fast. The worker must be running for the event history, the hidden counter and trending to be recorded. Likes are also written synchronously to `favorites`, so the like counter works without it.

### Account deletion

`DELETE /api/v1/me` with `{"password": "..."}` permanently removes the account and everything attached to it. The password is required so a stolen access token alone cannot wipe an account.

The data lives in two systems that cannot share one transaction, so the order of the steps is what makes it safe:

1. **Initiate**: load the account and identity, verify the password, then take a snapshot of the Redis state (profile vector and seen set).
2. **Delete Redis data**: remove `account:vec`, `account:seen` and `account:shown`. This step is reversible because of the snapshot.
3. **Delete the account row in Postgres**: a single `DELETE` statement. `identities`, `sessions`, `favorites` and `events` reference `accounts` with `ON DELETE CASCADE`, so they disappear in the same statement, and Postgres makes that statement atomic by itself. This is the point of no return, which is why it goes last.
4. **Rollback**: if step 2 or 3 fails, the profile vector and seen set are written back from the snapshot, nothing is lost and the user can try again.

Other things that make deletion consistent:

- Every authenticated request checks that the account still exists, so an access token issued before the deletion stops working immediately instead of at its expiry.
- Events that were already queued in the Redis Stream for a deleted account are dropped by the worker (the insert fails on the foreign key and is acknowledged) instead of being retried forever.
- Trending counters are aggregate and anonymous, so they are not touched.

### Database tables

The database stores **no film catalog**, only embeddings keyed by TMDB id. Everything else about a film (title, poster, cast) is fetched from TMDB and cached.

| Table | Purpose |
|---|---|
| `accounts` | `id`, `email` (unique, case-insensitive), `name`, `create_time` |
| `identities` | `account_id` (PK, FK), `password_hash` (bcrypt). Credentials are kept apart from the account |
| `sessions` | refresh tokens stored as hashes with expiry and revocation. Refresh tokens rotate; reusing an old one revokes the whole family |
| `favorites` | liked titles per account, primary key `(account_id, media_type, tmdb_id)` |
| `events` | append-only history of `view`, `like` and `dislike` (hide) events, used to rebuild profiles and for the hidden counter |
| `embeddings` | `tmdb_id`, `media_type`, `embedding vector(768)`, `content_hash`, `update_time`, with the HNSW cosine index. The hash lets re-ingest skip unchanged titles |

The whole schema lives in one file, `database/migrations.txt`, and runs on API start or with `make migrate`.

### Pages

| Page | Purpose |
|---|---|
| `/feed.html` | personalized feed with match scores |
| `/catalog.html` | all indexed titles with pagination; liked state stays visible |
| `/favorites.html` | your likes |
| `/account.html` | name, email, like and hidden counts, genres you like and hide, account deletion |
| `/login.html`, `/register.html` | auth |

Every page is self-contained (inline CSS and JS). A Content Security Policy is generated at startup from the hashes of those inline blocks, so restart the API after editing a page.

### Limitations

- Content-based only: no collaborative filtering and no notion of quality.
- One profile vector per user, so very different tastes get averaged.
- Weights, the 0.9 decay and λ = 0.7 are sensible defaults, not tuned values.
- The feed is only as good as the index: with a few dozen titles it will look like trending.

## Setup

### Requirements

- Go 1.27+
- PostgreSQL with the `pgvector` extension (`brew install pgvector`)
- Redis
- [Ollama](https://ollama.com) with the embedding model: `ollama pull nomic-embed-text`
- A TMDB API key

### Configure

Create a `.env` file in the project root (it is git-ignored):

```bash
DATABASE_URL=postgres://user:password@localhost:5432/movie_personalizer?sslmode=disable
JWT_SECRET=at-least-32-characters-long-random-string
TMDB_API_KEY=your-tmdb-api-key
```

Optional settings and their defaults:

| Variable | Default |
|---|---|
| `HTTP_ADDR` | `:8080` |
| `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB` | `localhost:6379`, empty, `0` |
| `OLLAMA_URL` | `http://localhost:11434` |
| `EMBEDDING_MODEL` | `nomic-embed-text` |
| `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL` | `24h`, `720h` (30 days) |
| `APP_ENV`, `LOG_LEVEL` | `development`, `info` |

Then create the database and the schema:

```bash
createdb movie_personalizer
make migrate
```

### Import content

Nothing is imported automatically. Run the ingest command whenever you want to grow the index:

```bash
make ingest
make ingest ARGS="-type tv -source popular -pages 1"
make ingest ARGS="-type movie -ids 603,27205"
make ingest ARGS="-refresh"
```

| Flag | Default | Meaning |
|---|---|---|
| `-type` | `movie,tv` | media types |
| `-source` | `popular,top_rated` | TMDB lists |
| `-pages` | `5` | pages per list, 20 items each |
| `-ids` | | explicit TMDB ids instead of lists |
| `-workers` | `4` | concurrent embedding workers |
| `-refresh` | `false` | re-embed items already indexed (unchanged content is still skipped) |
| `-debug` | `false` | per-item logging |

The command checks that Ollama is reachable and the model is pulled, skips items that are already indexed or have a too-short description, and stops cleanly on Ctrl+C.

### Run

```bash
make run
make worker
```

Open http://localhost:8080 and register an account.

## API

All routes are under `/api/v1`.

| Method | Path | Notes |
|---|---|---|
| POST | `/auth/register`, `/auth/login` | returns account, access and refresh tokens |
| POST | `/auth/refresh`, `/auth/logout` | refresh tokens rotate, reuse revokes the whole family |
| GET | `/me`, `/me/taste` | account, like/hidden counts and liked or hidden genres |
| DELETE | `/me` | deletes the account and all its data, body `{password}`, returns 204 |
| GET | `/catalog?type=&page=&limit=` | every indexed title, paginated |
| GET | `/feed?limit=` | personalized feed; each item has `match` (`similarity`, `percent`, `because`) |
| GET | `/trending`, `/search?q=` | |
| GET | `/media/{movie\|tv}/{id}`, `/media/{type}/{id}/similar` | |
| GET | `/favorites`, `/favorites/ids` | |
| PUT, DELETE | `/favorites/{type}/{id}` | like, and remove from favorites (does not change the taste profile) |
| POST | `/events` | `{tmdb_id, media_type, type: view\|like\|dislike}` |

Health: `GET /healthz`, `GET /readyz`.

Errors share one shape: `{"error": {"code", "message", "fields"}}`.

## Development

```bash
make lint
```

### Layout

```
main.go                      API entrypoint, calls transport.Start()
cmd/                         worker, ingest, migrate (thin mains)
database/
  common/                    Query, Search, Order, Direction, Nearest (package databasepg)
  gormdb/                    GORM connection and thin create, select, search (KNN), update, delete helpers
  redisdb/                   client, JSON cache, taste profiles, trending, event stream
  migrations.txt, migrations.go  one SQL file and database.Migrate
library/                     errors (error enum), vector (embedding math)
logger/                      slog setup
variables/                   .env loading and validation
project/
  common/<feature>/          GORM models and request and response DTOs (package <feature>pg)
  service/
    cmd/                     worker and ingest implementations
    internal/<feature>/      business logic and stores built on gormdb, no SQL text
    transport/<feature>/     Echo handlers (package <feature>gt)
    transport/               router, error handler, validator, Start()
web/static/                  self-contained pages
docs/                        screenshots
```
