# GitHub CMS

A small CMS for a personal blog on GitHub Pages. You write posts in the admin page, and
it saves them as markdown in your `<username>.github.io` repo, builds the blog into plain
HTML, CSS and JS, and pushes it. No database: the repo is the database.

How it works: [docs/architecture.md](docs/architecture.md).

## Setup

1. Create a [GitHub token](https://github.com/settings/tokens/new?scopes=repo&description=GitHub%20CMS)
   with the `repo` scope.
2. Copy the config and fill it in (each value is explained in the file):

   ```sh
   cp .env.example .env
   ```

3. Run:

   ```sh
   make admin-build   # once
   make run
   ```

4. Open <http://localhost:8080> and enter your GitHub username and token. On the first sign in it creates the
   repo, turns on GitHub Pages and publishes the blog.

## Comments and reactions

Turn them on under **Appearance → Comments and reactions**, each on its own. They use
[giscus](https://giscus.app), which keeps them in GitHub Discussions of your blog repo.
Saving turns on Discussions for you; you only need to
[install the giscus app](https://github.com/apps/giscus) on the repo once.

## Visitor stats

Under **Stats**, connect a free [GoatCounter](https://www.goatcounter.com) account (no cookies, no
consent banner). The admin then shows how many people came and which posts they read the most.
The API key is saved encrypted in `DATA_DIR`, next to the GitHub token, never in the blog repo.
You can also show the read count on each post; for that, turn on **Allow adding visitor counts
on your website** in GoatCounter's settings.

## Google Search Console

Under **Search engines**, upload the HTML verification file Google gives you
(`google….html`). It is committed to the root of the blog repo, and publishing never removes it.

## Development

```sh
make test
make dev-admin   # admin page with hot reload on :5173, next to `make run`
```

## Docker

```sh
docker build -t github-cms .
docker run -p 8080:8080 --env-file .env -e DATA_DIR=/var/data -v github-cms-data:/var/data github-cms
```

Keep `/var/data` on a persistent volume (the token is saved there) and run one replica.

## Known limits

- Edited markdown directly on GitHub? Click **Rebuild** in the admin so the blog catches up.
- Markdown footnotes are lost when you edit a post in the admin.
- Uploaded images stay in the repo even if you remove them from the post.
