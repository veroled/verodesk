/**
 * VeroAds Cinema Stage — Player 16:9 integrale multi-slide con pre-buffering video zero-scatti.
 * Tutti i video restano pre-caricati nel DOM (zero video.load() al cambio slide, zero backdrop-filter sopra video).
 * Zero cookie, zero tracker terzi, 0% CPU/GPU durante la sessione remota (auto-pausa).
 */

export function initCinemaAdPlayer({ container, summaryVideoEl, track }) {
  if (!container) {
    return { pause() {}, resume() {} };
  }

  let campaign = null;
  let slides = [];
  let mediaEls = [];
  let idx = 0;
  let paused = false;
  let externallyPaused = false;
  let rafId = 0;
  let slideStartTs = 0;
  let elapsedBeforePause = 0;
  let completedOnce = false;

  const progressWrap = container.querySelector("[data-ad-progress]");
  const mediaBox = container.querySelector("[data-ad-media-box]");
  const brandLogoEl = container.querySelector("[data-ad-brand-logo]");
  const badgeEl = container.querySelector("[data-ad-badge]");
  const kickerEl = container.querySelector("[data-ad-kicker]");
  const headlineEl = container.querySelector("[data-ad-headline]");
  const sublineEl = container.querySelector("[data-ad-subline]");
  const copyWrap = container.querySelector("[data-ad-copy]");
  const ctaEl = container.querySelector("[data-ad-cta]");
  const btnPrev = container.querySelector("[data-ad-prev]");
  const btnPause = container.querySelector("[data-ad-pause]");
  const btnNext = container.querySelector("[data-ad-next]");

  let bars = [];

  function isPlaying() {
    return !paused && !externallyPaused && !document.hidden && slides.length > 0;
  }

  function updatePauseButton() {
    if (!btnPause) return;
    btnPause.textContent = paused ? "▶" : "❚❚";
    btnPause.setAttribute("aria-label", paused ? "Riprendi spot" : "Metti in pausa spot");
  }

  function setBarFills(activeIdx, pct) {
    bars.forEach((fill, i) => {
      if (i < activeIdx) {
        fill.style.transform = "scaleX(1)";
      } else if (i === activeIdx) {
        fill.style.transform = `scaleX(${Math.max(0, Math.min(1, pct)).toFixed(4)})`;
      } else {
        fill.style.transform = "scaleX(0)";
      }
    });
  }

  function animateCopy() {
    if (!copyWrap) return;
    copyWrap.classList.remove("is-live");
    requestAnimationFrame(() => copyWrap.classList.add("is-live"));
  }

  function buildMediaNodes() {
    if (!mediaBox) return;
    mediaBox.innerHTML = "";
    mediaEls = slides.map((s) => {
      if (s.type === "video") {
        const v = document.createElement("video");
        v.className = "cinema-video";
        v.src = s.src;
        v.muted = true;
        v.defaultMuted = true;
        v.playsInline = true;
        v.setAttribute("playsinline", "");
        v.setAttribute("muted", "");
        v.preload = "auto";
        v.disablePictureInPicture = true;
        mediaBox.appendChild(v);
        return v;
      }
      const img = document.createElement("img");
      img.className = "cinema-img cinema-packshot";
      img.src = s.src;
      img.alt = s.headline || campaign?.brand || "Sponsor";
      img.decoding = "async";
      mediaBox.appendChild(img);
      return img;
    });
  }

  function showSlide(nextIdx, fromUser = false) {
    if (!slides.length) return;
    if (nextIdx >= slides.length) {
      if (!completedOnce && campaign) {
        completedOnce = true;
        track("sponsor_complete", { campaign: campaign.id, slides: slides.length });
      }
      nextIdx = 0;
    } else if (nextIdx < 0) {
      nextIdx = slides.length - 1;
    }

    idx = nextIdx;
    const s = slides[idx];
    elapsedBeforePause = 0;
    slideStartTs = performance.now();
    setBarFills(idx, 0);

    if (kickerEl) kickerEl.textContent = s.kicker || "";
    if (headlineEl) headlineEl.textContent = s.headline || "";
    if (sublineEl) sublineEl.textContent = s.subline || "";
    if (ctaEl && campaign) {
      ctaEl.href = `${campaign.ctaUrl}&utm_content=${encodeURIComponent(s.id || String(idx))}`;
    }
    animateCopy();

    mediaEls.forEach((el, i) => {
      const active = i === idx;
      el.classList.toggle("is-active", active);
      if (el.tagName === "VIDEO") {
        if (active) {
          try {
            if (el.currentTime > 0.1) el.currentTime = 0;
          } catch {
            // ignore seek before metadata
          }
          if (isPlaying()) el.play().catch(() => {});
        } else {
          el.pause();
        }
      } else if (active) {
        el.classList.remove("ken-burns");
        requestAnimationFrame(() => el.classList.add("ken-burns"));
      }
    });

    if (campaign && fromUser) {
      track("sponsor_slide", { campaign: campaign.id, slide: s.id || idx, type: s.type });
    }
  }

  function tick(now) {
    rafId = requestAnimationFrame(tick);
    if (!isPlaying()) return;
    const s = slides[idx];
    const el = mediaEls[idx];
    if (!s || !el) return;

    if (s.type === "video" && el.readyState >= 2 && Number.isFinite(el.duration) && el.duration > 0.2) {
      const targetDur = Math.min(el.duration, (s.durationMs || 6000) / 1000);
      const pct = el.currentTime / targetDur;
      setBarFills(idx, pct);
      if (el.ended || pct >= 0.995) {
        showSlide(idx + 1, false);
      }
      return;
    }

    const dur = Math.max(2000, Number(s.durationMs || 5000));
    const elapsed = elapsedBeforePause + (now - slideStartTs);
    const pct = elapsed / dur;
    setBarFills(idx, pct);
    if (pct >= 1) {
      showSlide(idx + 1, false);
    }
  }

  function syncPlayback() {
    const el = mediaEls[idx];
    if (!el) return;
    if (isPlaying()) {
      slideStartTs = performance.now();
      if (el.tagName === "VIDEO") {
        el.play().catch(() => {});
      }
    } else {
      elapsedBeforePause += performance.now() - slideStartTs;
      if (el.tagName === "VIDEO") {
        el.pause();
      }
    }
  }

  function renderProgressBars() {
    if (!progressWrap) return;
    progressWrap.innerHTML = "";
    bars = slides.map((s, i) => {
      const seg = document.createElement("button");
      seg.type = "button";
      seg.className = "cinema-seg";
      seg.setAttribute("aria-label", `Slide ${i + 1}: ${s.headline || s.id}`);
      const fill = document.createElement("span");
      fill.className = "cinema-seg-fill";
      seg.appendChild(fill);
      seg.addEventListener("click", (ev) => {
        ev.preventDefault();
        ev.stopPropagation();
        showSlide(i, true);
      });
      progressWrap.appendChild(seg);
      return fill;
    });
  }

  btnPrev?.addEventListener("click", (ev) => {
    ev.preventDefault();
    ev.stopPropagation();
    showSlide(idx - 1, true);
  });

  btnNext?.addEventListener("click", (ev) => {
    ev.preventDefault();
    ev.stopPropagation();
    showSlide(idx + 1, true);
  });

  btnPause?.addEventListener("click", (ev) => {
    ev.preventDefault();
    ev.stopPropagation();
    paused = !paused;
    updatePauseButton();
    syncPlayback();
  });

  ctaEl?.addEventListener("click", () => {
    if (!campaign) return;
    const s = slides[idx];
    track("sponsor_click", {
      campaign: campaign.id,
      slot: "cinema-home",
      slide: s?.id || idx,
    });
  });

  document.addEventListener("visibilitychange", syncPlayback);

  fetch("/campaigns.json")
    .then((r) => (r.ok ? r.json() : null))
    .then((data) => {
      const list = Array.isArray(data?.campaigns) ? data.campaigns : [];
      if (!list.length) return;
      campaign = list[0];
      slides = Array.isArray(campaign.slides) ? campaign.slides : [];
      if (!slides.length) return;

      if (brandLogoEl && campaign.brandLogo) brandLogoEl.src = campaign.brandLogo;
      if (badgeEl && campaign.badge) badgeEl.textContent = campaign.badge;
      if (ctaEl) {
        ctaEl.textContent = `${campaign.ctaLabel || "Scopri"} →`;
        ctaEl.href = campaign.ctaUrl;
      }
      if (summaryVideoEl && campaign.summaryVideo) {
        summaryVideoEl.src = campaign.summaryVideo;
      }

      buildMediaNodes();
      renderProgressBars();
      updatePauseButton();
      showSlide(0, false);
      track("sponsor_impression", { campaign: campaign.id, slot: "cinema-home", slides: slides.length });
      rafId = requestAnimationFrame(tick);
    })
    .catch(() => {
      // fallback static poster already visible
    });

  return {
    pause() {
      externallyPaused = true;
      syncPlayback();
    },
    resume() {
      externallyPaused = false;
      syncPlayback();
    },
    destroy() {
      if (rafId) cancelAnimationFrame(rafId);
    },
  };
}
