// Small helpers for the blog: color mode, copy buttons, heading links,
// table of contents highlight and reading progress.
(function () {
  var root = document.documentElement
  // Dark is the default; "system" only switches to light when the reader's system asks for it.
  var media = matchMedia('(prefers-color-scheme: light)')

  // Color mode: system, light or dark. Previews force a mode, so skip them.
  var toggle = document.querySelector('.theme-toggle')
  if (toggle && !root.hasAttribute('data-preview')) {
    var mode = 'system'
    try { mode = localStorage.getItem('theme') || 'system' } catch (e) {}

    var apply = function () {
      try {
        if (mode === 'system') localStorage.removeItem('theme')
        else localStorage.setItem('theme', mode)
      } catch (e) {}
      var light = mode === 'light' || (mode === 'system' && media.matches)
      root.dataset.theme = light ? 'light' : 'dark'
      toggle.dataset.mode = mode
      toggle.setAttribute('aria-label', 'Color mode: ' + mode + '. Change')
    }

    toggle.hidden = false
    apply()
    toggle.addEventListener('click', function () {
      mode = { system: 'light', light: 'dark', dark: 'system' }[mode]
      apply()
    })
    media.addEventListener('change', function () {
      if (mode === 'system') apply()
    })
  }

  // Copy buttons on code blocks
  document.querySelectorAll('.code-block').forEach(function (block) {
    var button = block.querySelector('.copy')
    if (!button || !navigator.clipboard) return
    button.hidden = false
    button.addEventListener('click', function () {
      navigator.clipboard.writeText(block.querySelector('pre').innerText).then(function () {
        button.textContent = 'Copied'
        setTimeout(function () { button.textContent = 'Copy' }, 1500)
      })
    })
  })

  // "#" links next to headings
  document.querySelectorAll('.prose h2[id], .prose h3[id]').forEach(function (h) {
    var a = document.createElement('a')
    a.href = '#' + h.id
    a.className = 'anchor'
    a.textContent = '#'
    a.setAttribute('aria-hidden', 'true')
    a.tabIndex = -1
    h.appendChild(a)
  })

  // Highlight the table of contents item for the heading on screen
  var links = document.querySelectorAll('.toc a')
  if (links.length && 'IntersectionObserver' in window) {
    var observer = new IntersectionObserver(function (entries) {
      entries.forEach(function (entry) {
        if (!entry.isIntersecting) return
        links.forEach(function (link) {
          link.classList.toggle('active', link.getAttribute('href') === '#' + entry.target.id)
        })
      })
    }, { rootMargin: '0px 0px -75% 0px' })
    links.forEach(function (link) {
      var target = document.getElementById(decodeURIComponent(link.getAttribute('href').slice(1)))
      if (target) observer.observe(target)
    })
  }

  // Reading progress bar
  var bar = document.querySelector('.progress')
  if (bar) {
    var frame = null
    var update = function () {
      frame = null
      var max = root.scrollHeight - innerHeight
      bar.style.setProperty('--progress', max > 0 ? Math.min(1, scrollY / max) : 0)
    }
    var schedule = function () { if (!frame) frame = requestAnimationFrame(update) }
    addEventListener('scroll', schedule, { passive: true })
    addEventListener('resize', schedule)
    update()
  }
})()

// Share buttons: the system share sheet (phones, Safari, Edge) and "copy link".
// They need JavaScript, so they stay hidden until it runs.
;(function () {
  var box = document.querySelector('.share-actions')
  if (!box) return
  var url = box.dataset.shareUrl || location.href.split('#')[0]

  var native = box.querySelector('.share-native')
  if (native && navigator.share) {
    native.hidden = false
    native.addEventListener('click', function () {
      navigator.share({ title: box.dataset.shareTitle, text: box.dataset.shareText, url: url }).catch(function () {})
    })
  }

  var copy = box.querySelector('.share-copy')
  if (copy && navigator.clipboard) {
    copy.hidden = false
    copy.addEventListener('click', function () {
      navigator.clipboard.writeText(url).then(function () {
        copy.textContent = 'copied ✓'
        setTimeout(function () { copy.textContent = 'copy link' }, 1800)
      })
    })
  }
})()

// Comments and reactions: giscus, with the blog's colors in both color modes.
// The theme follows the reader's color mode, also when they change it.
;(function () {
  var box = document.querySelector('.giscus[data-repo]')
  if (!box) return
  var root = document.documentElement
  var theme = function () { return root.dataset.theme === 'light' ? box.dataset.themeLight : box.dataset.themeDark }

  var s = document.createElement('script')
  s.src = 'https://giscus.app/client.js'
  s.async = true
  s.crossOrigin = 'anonymous'
  var attrs = {
    'data-repo': box.dataset.repo,
    'data-repo-id': box.dataset.repoId,
    'data-category': box.dataset.category,
    'data-category-id': box.dataset.categoryId,
    // One discussion per post, found by its path, so it survives title changes.
    'data-mapping': 'specific',
    'data-term': box.dataset.term,
    'data-strict': '1',
    'data-reactions-enabled': box.dataset.reactions,
    'data-emit-metadata': '0',
    'data-input-position': 'top',
    'data-theme': theme(),
    'data-lang': 'en',
    'data-loading': 'lazy'
  }
  for (var k in attrs) s.setAttribute(k, attrs[k])
  box.appendChild(s)

  new MutationObserver(function () {
    var frame = box.querySelector('iframe.giscus-frame')
    if (frame) frame.contentWindow.postMessage({ giscus: { setConfig: { theme: theme() } } }, 'https://giscus.app')
  }).observe(root, { attributes: true, attributeFilter: ['data-theme'] })
})()

// Read count on posts, from GoatCounter's public counter. It needs "Allow adding
// visitor counts on your website" in the GoatCounter settings; without it, or before
// the first visit, the count stays hidden.
;(function () {
  var el = document.querySelector('.views[data-goatcounter]')
  if (!el || !window.fetch) return
  var url = 'https://' + el.dataset.goatcounter + '.goatcounter.com/counter/' + encodeURIComponent(el.dataset.path) + '.json'
  fetch(url)
    .then(function (res) { return res.ok ? res.json() : null })
    .then(function (data) {
      if (!data || !data.count) return
      el.textContent = data.count + (data.count === '1' ? ' read' : ' reads')
      el.hidden = false
    })
    .catch(function () {})
})()
