# GitHub CMS

GitHub CMS manages the content of your GitHub Pages blog in the `<username>.github.io`
repo. It builds the blog from markdown files into plain HTML, CSS and JS. There is no
database: the repo is the database.

This project contains:
1. A Go server that you run on your own machine or a VM.
2. An admin page (React + Vite) where you manage your content. It is built into the Go
   server, so there is only one thing to run.
3. The blog: plain HTML, CSS and JS that the server pushes to your GitHub Pages repo.

- [Architecture](#architecture-diagram): the parts of the system and how they connect
- [Flowcharts](#flowcharts): saving a post, first sign-in
- [Sequence diagrams](#sequence-diagrams): sign in, publish a post, read the blog

## Architecture diagram

![Architecture](github-cms.drawio.png)

## Project structure

The code follows hexagonal architecture: the services hold the logic and only know the
interfaces in `port`. The adapters do the real work behind those interfaces (call GitHub,
render HTML, save the token).

```text
cmd/server/          main: reads the config, starts the server, stops it cleanly
internal/
  bootstrap/         builds every part and connects them
  transport/http/    the API: routes, handlers, request/response types, auth middleware
  port/              interfaces and shared types (Article, Content, Index, …)

  # Services: one per box in the architecture diagram
  auth/              sign in with a GitHub token
  article/           posts and pages
  site/              set up the blog repo and publish
  siteconfig/        colors, fonts, menu
  profile/           the About page
  project/           the Projects page
  media/             image uploads

  # Adapters
  github/            GitHub Interface: API client, and a store that keeps content as files
  blog/              renders the blog: markdown to HTML, templates, CSS, JS
  token/             saves the GitHub token on disk, encrypted

  fake/              in-memory adapters for tests
pkg/                 small helpers with no app logic (slug, front matter, crypto, …)
web/admin/           the admin UI (React + Vite), built into the Go binary
docs/                this document and its diagrams
```

## Flowcharts

### Saving a post

```mermaid
flowchart TD
    start(["Click Publish"]) --> valid{"Signed in and<br/>the post is valid?"}
    valid -->|no| error["Show an error"]
    valid -->|yes| build["Build only the pages<br/>this post changes"]
    build --> push["Push the post and the pages<br/>to GitHub in one commit"]
    push --> live(["The blog updates<br/>in about a minute"])
```

Changes that show on every page (colors, fonts, menu, profile, projects) build every page
instead.

### First sign-in

```mermaid
flowchart TD
    start(["Open the admin"]) --> signed{"Signed in?"}
    signed -->|yes| home(["Your posts"])
    signed -->|no| login["Paste a GitHub token"]
    login --> yours{"Is it your<br/>GitHub account?"}
    yours -->|no| login
    yours -->|yes| ready{"Is the blog<br/>set up?"}
    ready -->|yes| home
    ready -->|no| setup["Create the repo, turn on<br/>GitHub Pages, publish the blog"]
    setup --> home
```

## Sequence diagrams

The participants are the boxes of the architecture drawing in
[github-cms.drawio.png](github-cms.drawio.png).

### Sign in

![Sign in](diagrams/sign-in.png)

Source: [diagrams/sign-in.plantuml](diagrams/sign-in.plantuml)

### Publish a post

![Publish a post](diagrams/publish-post.png)

Source: [diagrams/publish-post.plantuml](diagrams/publish-post.plantuml)

### Read the blog

![Read the blog](diagrams/read-blog.png)

Source: [diagrams/read-blog.plantuml](diagrams/read-blog.plantuml)
