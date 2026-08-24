/* hodgkin-hh web console. Loads the bundled squid-axon case, calls
   POST /api/trace and draws the membrane potential line returned by
   the backend. No waveform is fabricated on the page. */

"use strict";

const input = document.getElementById("input");
const statusEl = document.getElementById("status");
const btnExample = document.getElementById("btnExample");
const btnTrace = document.getElementById("btnTrace");
const btnThreshold = document.getElementById("btnThreshold");
const resultCard = document.getElementById("resultCard");
const verdictEl = document.getElementById("verdict");
const statsEl = document.getElementById("stats");
const chartEl = document.getElementById("chart");
const gatesEl = document.getElementById("gates");

let lastTrace = null;

function setStatus(msg, cls) {
  statusEl.textContent = msg;
  statusEl.className = "status " + (cls || "");
}

function esc(s) {
  return String(s).replace(/[&<>"]/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;",
  }[c]));
}

function fmt(v, d) {
  if (v === undefined || v === null || Number.isNaN(v)) return "-";
  return Number(v).toFixed(d === undefined ? 3 : d);
}

async function loadExample() {
  try {
    const r = await fetch("/api/example");
    const data = await r.json();
    input.value = JSON.stringify(data, null, 2);
    setStatus("Example loaded. Press Compute trace.", "ok");
  } catch (e) {
    setStatus("Loading example failed: " + e.message, "err");
  }
}

function readCase() {
  try {
    return JSON.parse(input.value);
  } catch (e) {
    setStatus("JSON parse failed: " + e.message, "err");
    return null;
  }
}

function renderTrace(resp) {
  resultCard.hidden = false;
  if (!resp || resp.ok === false) {
    verdictEl.textContent = "No result";
    verdictEl.className = "verdict err";
    statsEl.textContent = "error: " + (resp && resp.error ? resp.error : "unknown failure");
    chartEl.innerHTML = "";
    gatesEl.innerHTML = "";
    lastTrace = null;
    return;
  }
  lastTrace = resp;

  if (resp.has_spike) {
    verdictEl.textContent = "Action potential: YES (" + resp.spike_count + " spike" +
      (resp.spike_count === 1 ? "" : "s") + ")";
    verdictEl.className = "verdict spike";
  } else {
    verdictEl.textContent = "Action potential: no";
    verdictEl.className = "verdict no-spike";
  }

  const stats = [
    "method " + (resp.method || "rk4") + "  dt " + fmt(resp.dt_ms, 4) + " ms  steps " + resp.steps,
    "initial " + fmt(resp.initial_mV, 2) + " mV  final " + fmt(resp.final_mV, 2) +
      " mV  rest " + fmt(resp.resting_mV, 2) + " mV",
    "peak " + fmt(resp.peak_mV, 2) + " mV at " + fmt(resp.peak_time_ms, 3) +
      " ms  overshoot " + fmt(resp.overshoot_mV, 2) + " mV",
  ].join("\n");
  statsEl.textContent = stats;

  drawV(chartEl, resp.t_ms, resp.v_mV, resp.has_spike ? resp.crossing_times_ms : null);
  drawGates(gatesEl, resp.t_ms, resp.m, resp.h, resp.n);
}

function drawV(target, t, v, crossings) {
  const width = 920;
  const height = 300;
  const pad = { l: 52, r: 14, t: 14, b: 30 };
  if (!t || t.length < 2) {
    target.innerHTML = "<p>no voltage samples</p>";
    return;
  }
  const t0 = t[0];
  const t1 = t[t.length - 1];
  let vMin = Math.min(...v);
  let vMax = Math.max(...v);
  const span = vMax - vMin;
  vMin -= span * 0.12;
  vMax += span * 0.12;

  const x = (ti) => pad.l + ((ti - t0) / (t1 - t0)) * (width - pad.l - pad.r);
  const y = (vi) => pad.t + (1 - (vi - vMin) / (vMax - vMin)) * (height - pad.t - pad.b);

  let d = "";
  for (let i = 0; i < v.length; i++) {
    d += (i === 0 ? "M" : "L") + x(t[i]).toFixed(2) + " " + y(v[i]).toFixed(2);
  }

  let grid = "";
  for (let gi = 0; gi <= 4; gi++) {
    const vv = vMin + (gi / 4) * (vMax - vMin);
    grid += line(x(t0), y(vv), x(t1), y(vv), "#e7edf3") +
      label(x(t0) + 4, y(vv) - 4, fmt(vv, 1));
  }
  for (let gi = 0; gi <= 4; gi++) {
    const tt = t0 + (gi / 4) * (t1 - t0);
    grid += line(x(tt), y(vMin), x(tt), y(vMax), "#eef2f6") +
      label(x(tt) - 8, height - pad.b + 16, fmt(tt, 1));
  }

  let markers = "";
  if (crossings && crossings.length) {
    markers = crossings.map((ct) => {
      const cx = x(ct);
      return '<line x1="' + cx.toFixed(1) + '" y1="' + pad.t + '" x2="' + cx.toFixed(1) +
        '" y2="' + (height - pad.b) + '" stroke="#b3352c" stroke-dasharray="4 3" stroke-width="1"/>';
    }).join("");
  }

  target.innerHTML =
    '<svg viewBox="0 0 ' + width + " " + height + '" role="img" aria-label="membrane potential">' +
    grid + markers +
    '<path d="' + d + '" fill="none" stroke="#2b6cb0" stroke-width="2"/>' +
    '<text x="' + pad.l + '" y="14" fill="#5b6b7b" font-size="12">V(t) mV</text>' +
    '<text x="' + (width / 2) + '" y="' + (height - 4) + '" fill="#5b6b7b" font-size="12" text-anchor="middle">time (ms)</text>' +
    "</svg>";
}

function drawGates(target, t, m, h, n) {
  const width = 920;
  const height = 150;
  const pad = { l: 52, r: 14, t: 14, b: 26 };
  if (!t || t.length < 2) {
    target.innerHTML = "";
    return;
  }
  const t0 = t[0];
  const t1 = t[t.length - 1];
  const x = (ti) => pad.l + ((ti - t0) / (t1 - t0)) * (width - pad.l - pad.r);
  const y = (v) => pad.t + (1 - v) * (height - pad.t - pad.b);
  const series = [
    { name: "m", data: m, color: "#c05621" },
    { name: "h", data: h, color: "#2b6cb0" },
    { name: "n", data: n, color: "#2f855a" },
  ];
  let paths = "";
  for (const s of series) {
    if (!s.data || !s.data.length) continue;
    let d = "";
    for (let i = 0; i < s.data.length; i++) {
      d += (i === 0 ? "M" : "L") + x(t[i]).toFixed(2) + " " + y(s.data[i]).toFixed(2);
    }
    paths += '<path d="' + d + '" fill="none" stroke="' + s.color +
      '" stroke-width="1.6" opacity="0.85"/>';
  }
  let legend = "";
  series.forEach((s, i) => {
    legend += '<circle cx="' + (pad.l + i * 42 + 6) + '" cy="12" r="4" fill="' + s.color + '"/>' +
      '<text x="' + (pad.l + i * 42 + 16) + '" y="16" fill="#5b6b7b" font-size="12">' + s.name + "</text>";
  });
  target.innerHTML =
    '<svg viewBox="0 0 ' + width + " " + height + '" role="img" aria-label="gating variables">' +
    '<line x1="' + pad.l + '" y1="' + (height - pad.b) + '" x2="' + (width - pad.r) +
    '" y2="' + (height - pad.b) + '" stroke="#dbe3ea"/>' +
    '<text x="' + pad.l + '" y="14" fill="#5b6b7b" font-size="12">gates m h n</text>' +
    legend +
    paths +
    "</svg>";
}

function line(x1, y1, x2, y2, stroke) {
  return '<line x1="' + x1.toFixed(1) + '" y1="' + y1.toFixed(1) + '" x2="' + x2.toFixed(1) +
    '" y2="' + y2.toFixed(1) + '" stroke="' + stroke + '"/>';
}

function label(x, y, text) {
  return '<text x="' + x.toFixed(1) + '" y="' + y.toFixed(1) +
    '" fill="#8a9aa8" font-size="10">' + esc(text) + "</text>";
}

async function computeTrace() {
  const body = readCase();
  if (!body) return;
  setStatus("Integrating…");
  btnTrace.disabled = true;
  try {
    const r = await fetch("/api/trace", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    const resp = await r.json();
    renderTrace(resp);
    if (resp && resp.ok === false) {
      setStatus("trace failed: " + resp.error, "err");
    } else {
      setStatus("trace computed by POST /api/trace", "ok");
    }
  } catch (e) {
    setStatus("Request failed: " + e.message, "err");
    renderTrace({ ok: false, error: e.message });
  } finally {
    btnTrace.disabled = false;
  }
}

async function computeThreshold() {
  const body = readCase();
  if (!body) return;
  if (!body.scan) {
    body.scan = { iMin: 0, iMax: 100, tol: 0.05, targetSpikes: 1 };
  }
  setStatus("Sweeping stimulus amplitude…");
  btnThreshold.disabled = true;
  try {
    const r = await fetch("/api/threshold", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    const resp = await r.json();
    resultCard.hidden = false;
    if (resp && resp.ok === false) {
      verdictEl.textContent = "Threshold scan failed";
      verdictEl.className = "verdict err";
      statsEl.textContent = "error: " + resp.error;
      chartEl.innerHTML = "";
      gatesEl.innerHTML = "";
      setStatus("threshold failed: " + resp.error, "err");
      return;
    }
    if (resp.found) {
      verdictEl.textContent = "Firing threshold: " + fmt(resp.threshold_uA_cm2, 3) + " uA/cm^2";
      verdictEl.className = "verdict spike";
      statsEl.textContent =
        "spikes at threshold: " + resp.spikes_at_threshold +
        "   simulations: " + resp.scan_iterations;
    } else {
      verdictEl.textContent = "No firing amplitude found in scan range";
      verdictEl.className = "verdict no-spike";
      statsEl.textContent = "raise iMax and try again";
    }
    if (resp.trace && resp.trace.ok) {
      drawV(chartEl, resp.trace.t_ms, resp.trace.v_mV, null);
      drawGates(gatesEl, resp.trace.t_ms, resp.trace.m, resp.trace.h, resp.trace.n);
    }
    setStatus("threshold scanned via POST /api/threshold", "ok");
  } catch (e) {
    setStatus("Request failed: " + e.message, "err");
  } finally {
    btnThreshold.disabled = false;
  }
}

btnExample.addEventListener("click", loadExample);
btnTrace.addEventListener("click", computeTrace);
btnThreshold.addEventListener("click", computeThreshold);

window.addEventListener("load", loadExample);
