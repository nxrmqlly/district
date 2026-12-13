# district

hacker news-like selfhostable forum

![a post](./assets/post.png)

<details>
  <summary>view more screenshots</summary>

  ![home page](./assets/home.png)
  ![user profile page](./assets/user-profile.png)
  ![settings page](./assets/settings-page.png)
  ![admin page](./assets/admin-page.png)
  
</details>

## what is it?

district is a small, self hostable discussion forum inspired primarily by [hacker news](https://news.ycombinator.com);
it is structured around posts, comments, and community moderation.

it is aimed to be configurable and mostly intended for small communities that receive focused discussion.

## features

1. super minimal UI, works without javascript.
2. posts, comments and threaded discussions
3. upvote/downvote posts and comments
4. user profiles (`/u/username`) and user karma
5. user, moderator and admin roles
6. customizable and themable (see: [configuration](#configuration))

## getting started

### using docker compose

```sh
# 1. clone the repository and cd into it
git clone https://github.com/nxrmqlly/district
cd district

# 2. rename the config files
cp config.example.toml config.toml
cp example.env .env

# 3. populate the env and edit the config files to your liking!

# 4. finally, run
docker compose up -d
```

### building from scratch

```sh
# 1. clone the repository and cd into it
git clone https://github.com/nxrmqlly/district
cd district

# 2. rename the config files
cp config.example.toml config.toml
cp example.dev.env .env  # !!!! IMPORTANT: use example.dev.env, NOT example.env 

# 3. populate the env and edit the config files to your liking!

# 4. build!
go build -trimpath -ldflags="-s -w" -o district .

# 5. run!
./district
```

> visit at [localhost:2468](http://localhost:2468) (if you didn't change the port)

## configuration

district is configured through two files:

- `config.toml`: site settings, registration, feeds, themes, workers, etc.
- `.env`: secrets / environment vars

see `config.example.toml` [(here)](./config.example.toml) and `example.env` [(here)](./example.env) for reference

### theming

having a `./themes/` directory lets you configure and write your own custom site theme and colors. 
the theme format can be seen here: [themes/everforest-dark.css](themes/everforest-dark.css)

1. create a new `theme-name.css` file in `themes/` (change the theme name ofc.)
2. copy an existing theme into it and edit the colors 
3. restart district, new themes will be detected automatically

## updating

1. pull the latest changes and rebuild/recreate the application
2. make sure to back up your PostgreSQL database before updating

## user roles

district has 3 roles: `user`, `moderator` and `admin`
- `user`: can create, edit, delete, vote on OWN posts and comments
- `moderator`: everything a user can do + edit and delete on ANY post and comment
- `admin`: everything a moderator can do + access `/admin` and promote / demote users to moderator

### adding and removing admins

use district as a cli,

if you are using docker compose:
```sh
# add an admin
docker compose run --rm app --add-admin username

# remove an admin
docker compose run --rm app --remove-admin username
```

else, just run the district binary as a cli tool:
```sh
# add an admin
district --add-admin username

# remove an admin
district --remove-admin username
```

## contributing

see [CONTRIBUTING.md](CONTRIBUTING.md)

## philosophy 

district is also a testimony to a set of software philosophy principles:

1. [server rendered](https://en.wikipedia.org/wiki/Server-side_scripting#Server-side_rendering) multi-page application.
2. no javascript framework, html is amazing
3. [progressively enhanced.](https://en.wikipedia.org/wiki/Progressive_enhancement)
4. [hypermedia](https://en.wikipedia.org/wiki/Hypermedia)-first. html is perfectly capable (and miles better) at representing information.
5. data integrity should be enforced as close to the data itself (often the database level!)
6. must work without javascript enabled on the client side
7. write your own MVC framework! the go standard library is nuts; use it.

you win on speed and simplicity, you lose on being the first person to adopt X framework and Y pattern.

### stack

driven by philosophy, district's stack is simple.

1. it's written in go, html and plain css.
2. generative tooling is amazing, we use [sqlc](https://sqlc.dev/) (no ORM!)
3. PostgreSQL 19 and its features.
4. htmx and alpine.js - dead simple progressive enhancement for us

## license

GNU AGPLv3-or-later
