# CTXbank website

The public site at https://ctxbank.hamzicodes.me. Static files, no build step, no tracking.

- `index.html`: one page with anchored sections, including `#how`, `#setup` and `#connect`
- `styles.css`, `app.js`: layout, notebook tabs, copy buttons, Connect check
- `404.html`, `favicon.svg`, `robots.txt`, `sitemap.xml`

## Connect

The Connect section takes the token from `ctx token` and calls
`http://localhost:<port>/api/status`. The token is sent only to the visitor's
own machine.

## Preview

```bash
cd website && python -m http.server 8080
```

Change the `?v=` number on the CSS, JS and favicon links when those files change.
