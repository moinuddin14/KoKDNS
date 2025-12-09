# KoKDNS Presentation

## Building a Production-Grade DNS Server in Go

This folder contains presentation slides for a talk about KoKDNS.

---

## Slide Order

| # | File | Topic |
|---|------|-------|
| 1 | [01-introduction.md](./01-introduction.md) | Title & Introduction |
| 2 | [02-dns-fundamentals.md](./02-dns-fundamentals.md) | DNS Basics |
| 3 | [03-architecture.md](./03-architecture.md) | Project Architecture |
| 4 | [04-configuration.md](./04-configuration.md) | Config Component |
| 5 | [05-server.md](./05-server.md) | Server Component |
| 6 | [06-handler.md](./06-handler.md) | Handler Component |
| 7 | [07-resolver.md](./07-resolver.md) | Upstream Resolver |
| 8 | [08-cache.md](./08-cache.md) | Cache Component |
| 9 | [09-logging.md](./09-logging.md) | Logging Component |
| 10 | [10-main.md](./10-main.md) | Main Entry Point |
| 11 | [11-building-running.md](./11-building-running.md) | Build & Run |
| 12 | [12-summary.md](./12-summary.md) | Summary & Q&A |

---

## Presentation Tips

- Each `---` in the markdown files represents a slide break
- Use a markdown-based presentation tool like:
  - [Marp](https://marp.app/)
  - [Slidev](https://sli.dev/)
  - [reveal-md](https://github.com/webpro/reveal-md)
  - [Deckset](https://www.deckset.com/) (macOS)

### Example with Marp

```bash
# Install marp-cli
npm install -g @marp-team/marp-cli

# Generate HTML slides
marp docs/01-introduction.md -o slides.html

# Or run a preview server
marp -s docs/
```

### Example with reveal-md

```bash
npm install -g reveal-md
reveal-md docs/ --theme night
```

---

## Estimated Duration

~30-45 minutes including demo
