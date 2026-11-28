// Web Audio API Tactile Synthesizer (Zero external audio files)
const SFX = {
  ctx: null,
  enabled() { return document.getElementById("sfxToggle")?.checked ?? true; },
  ensureCtx() {
    if (!this.ctx) {
      const AudioCtx = window.AudioContext || window.webkitAudioContext;
      this.ctx = new AudioCtx();
    }
    if (this.ctx.state === "suspended") this.ctx.resume();
  },
  keyClick() {
    if (!this.enabled()) return;
    this.ensureCtx();
    const now = this.ctx.currentTime;
    const osc = this.ctx.createOscillator();
    const gain = this.ctx.createGain();
    osc.type = "triangle";
    osc.frequency.setValueAtTime(540, now);
    osc.frequency.exponentialRampToValueAtTime(165, now + 0.032);
    gain.gain.setValueAtTime(0.13, now);
    gain.gain.exponentialRampToValueAtTime(0.001, now + 0.038);
    osc.connect(gain).connect(this.ctx.destination);
    osc.start(now);
    osc.stop(now + 0.042);
  },
  errorThud() {
    if (!this.enabled()) return;
    this.ensureCtx();
    const now = this.ctx.currentTime;
    const osc = this.ctx.createOscillator();
    const gain = this.ctx.createGain();
    osc.type = "sine";
    osc.frequency.setValueAtTime(135, now);
    osc.frequency.exponentialRampToValueAtTime(62, now + 0.1);
    gain.gain.setValueAtTime(0.2, now);
    gain.gain.exponentialRampToValueAtTime(0.001, now + 0.11);
    osc.connect(gain).connect(this.ctx.destination);
    osc.start(now);
    osc.stop(now + 0.12);
  },
  faceIdSuccess() {
    if (!this.enabled()) return;
    this.ensureCtx();
    const now = this.ctx.currentTime;
    [880, 1318.5].forEach((freq, i) => {
      const osc = this.ctx.createOscillator();
      const gain = this.ctx.createGain();
      osc.type = "sine";
      const t0 = now + i * 0.072;
      osc.frequency.setValueAtTime(freq, t0);
      gain.gain.setValueAtTime(0.001, t0);
      gain.gain.linearRampToValueAtTime(0.15, t0 + 0.015);
      gain.gain.exponentialRampToValueAtTime(0.001, t0 + 0.28);
      osc.connect(gain).connect(this.ctx.destination);
      osc.start(t0);
      osc.stop(t0 + 0.3);
    });
  }
};

let islandTimer = null;
function showFaceIdIsland(label = "记忆已强化", tone = "green") {
  const el = document.getElementById("faceIdIsland");
  el.classList.toggle("amber", tone === "amber");
  document.getElementById("faceIdLabel").textContent = label;
  const svg = el.querySelector("svg");
  svg.replaceWith(svg.cloneNode(true));
  el.classList.remove("hidden");
  SFX.faceIdSuccess();
  clearTimeout(islandTimer);
  islandTimer = setTimeout(() => el.classList.add("hidden"), 1300);
}

function speakWord(word) {
  if (!word) return;
  fetch(`/api/speak?word=${encodeURIComponent(word)}`).catch(() => {});
}

function retentionColor(pct) {
  if (pct >= 85) return "var(--green)";
  if (pct >= 60) return "var(--amber)";
  return "var(--red)";
}

function scaffoldLabel(lv) {
  if (lv <= 1) return { cls: "lv1", text: "Lv.1 初遇 · 首尾脚手架" };
  if (lv === 2) return { cls: "lv2", text: "Lv.2 熟悉 · 首字母提示" };
  return { cls: "lv3", text: "Lv.3 掌握 · 零提示盲拼" };
}

// Theme Switcher (Apple Light / Dark)
document.getElementById("themeToggle").addEventListener("change", e => {
  document.documentElement.setAttribute("data-theme", e.target.checked ? "light" : "dark");
});

// App State
const state = {
  view: "study",
  deckId: "daily",
  bootstrap: null,
  deckWords: [],
  study: {
    batch: [],
    phase: 0, // 0=Learn, 1=Erase&RecallMeaning, 2=SpellWord
    idx: 0,
    erased: false,
    reveal: null, // { ok, title, sub, word, meaning, example } -> pauses to show original word & meaning!
    peekWord: false,
    typed: "",
    wrongIdx: -1,
    mistakes: 0,
    recallMistakes: {},
    combo: 0,
    wordStart: 0
  },
  match: { left: [], right: [], matched: new Set(), selLeft: -1, mistakes: 0, start: 0, timerId: null },
  rush: { active: false, pool: [], idx: 0, typed: "", wrong: false, score: 0, combo: 0, totalKeys: 0, goodKeys: 0, endAt: 0, timerId: null }
};

async function refreshBootstrap() {
  const res = await fetch("/api/bootstrap");
  state.bootstrap = await res.json();
  const sel = document.getElementById("deckSelect");
  if (sel.options.length === 0) {
    state.bootstrap.decks.forEach(d => {
      const opt = document.createElement("option");
      opt.value = d.id;
      opt.textContent = d.title;
      sel.appendChild(opt);
    });
  }
  const weakTotal = (state.bootstrap.weak_words?.length || 0) + (state.bootstrap.imprecise_words?.length || 0);
  document.getElementById("weakBadge").textContent = weakTotal;
  renderWeakList();
  renderLeaderboards();
  renderDashboard();
}

async function loadDeck(deckId) {
  state.deckId = deckId;
  const res = await fetch(`/api/deck?id=${encodeURIComponent(deckId)}`);
  const data = await res.json();
  state.deckWords = data.words || [];
  startStudyBatch(data.queue || state.deckWords.slice(0, 5));
  initMatchGame();
  renderRushArena();
}

document.querySelectorAll(".nav-btn").forEach(btn => {
  btn.addEventListener("click", () => switchView(btn.dataset.view));
});
document.querySelectorAll(".seg-item").forEach(btn => {
  btn.addEventListener("click", () => {
    const ph = Number(btn.dataset.phase);
    const st = state.study;
    if (!st.batch.length) return;
    SFX.keyClick();
    st.phase = ph;
    st.idx = 0;
    st.erased = false;
    st.reveal = null;
    st.peekWord = false;
    st.typed = "";
    st.mistakes = 0;
    st.wrongIdx = -1;
    st.wordStart = Date.now();
    renderStudy();
    if (ph < 2 && st.batch[0]) speakWord(st.batch[0].text);
  });
});
document.getElementById("deckSelect").addEventListener("change", e => loadDeck(e.target.value));

function switchView(name) {
  state.view = name;
  document.querySelectorAll(".nav-btn").forEach(b => b.classList.toggle("active", b.dataset.view === name));
  document.querySelectorAll(".view").forEach(v => v.classList.toggle("active", v.id === `view-${name}`));
  if (name === "match" && state.match.left.length === 0) initMatchGame();
  if (name === "dashboard" || name === "weak" || name === "rush") refreshBootstrap();
}

// ================= VIEW 1: STUDY (LEARN -> RECALL -> SPELL + INTERLEAVED RE-QUEUE) =================
function startStudyBatch(words) {
  state.study = {
    batch: words.slice(0, 5).map(w => ({ ...w, _requeued: false })),
    phase: 0,
    idx: 0,
    erased: false,
    reveal: null,
    peekWord: false,
    typed: "",
    wrongIdx: -1,
    mistakes: 0,
    recallMistakes: {},
    combo: 0,
    wordStart: Date.now()
  };
  renderStudy();
  if (state.study.batch[0]) speakWord(state.study.batch[0].text);
}

// Interleaved Re-queue: insert missed word 2-3 cards later so working memory flushes first
function scheduleInterleavedRequeue(word) {
  if (word._requeued) return; // cap at 1 interleaved re-queue per round
  const st = state.study;
  const insertPos = Math.min(st.batch.length, st.idx + 3);
  st.batch.splice(insertPos, 0, { ...word, _requeued: true });
}

function matchChineseMeaning(word, input) {
  const s = (input || "").trim();
  if (s.length < 2) return false;
  if (Array.isArray(word.keywords)) {
    for (const kw of word.keywords) {
      if (kw && (s.includes(kw) || kw.includes(s))) return true;
    }
  }
  return (word.meaning || "").includes(s);
}

function renderCardMetaBar(w) {
  const sc = scaffoldLabel(w.scaffold_level || 1);
  const ret = w.reps > 0 ? w.retention : 100;
  const retLabel = w.reps > 0 ? `留存 ${ret}%` : "新词";
  return `
    <div class="card-meta-bar">
      <div style="display:flex;gap:8px;align-items:center">
        <span class="tag-pill ${sc.cls}">${sc.text}</span>
        ${w._requeued ? `<span class="tag-pill requeue">穿插回炉巩固</span>` : ""}
      </div>
      <div class="decay-mini" title="FSRS 实时记忆留存率">
        <span>${retLabel}</span>
        <div class="decay-track">
          <div class="decay-fill" style="width:${ret}%;background:${retentionColor(ret)}"></div>
        </div>
      </div>
    </div>
  `;
}

function renderStudy() {
  const st = state.study;
  document.querySelectorAll(".seg-item").forEach(p => {
    const ph = Number(p.dataset.phase);
    p.classList.toggle("active", ph === st.phase);
    p.classList.toggle("done", ph < st.phase);
  });
  document.getElementById("studyProgress").textContent = `${Math.min(st.idx + 1, st.batch.length)} / ${st.batch.length}`;
  document.getElementById("studyCombo").textContent = `连击 ${st.combo}`;

  const card = document.getElementById("studyCard");
  if (!st.batch.length || st.idx >= st.batch.length) {
    card.innerHTML = `
      <div class="word-hero" style="font-size:36px;color:var(--green)">本组学习完成</div>
      <div class="feedback-line">已更新 FSRS 遗忘曲线与留存率血条</div>
      <div class="btn-row">
        <button class="btn primary" onclick="loadDeck(state.deckId)">继续下一组</button>
        <button class="btn secondary" onclick="switchView('match')">词义连连看巩固</button>
        <button class="btn secondary" onclick="switchView('dashboard')">查看记忆仪表盘</button>
      </div>
    `;
    return;
  }

  const w = st.batch[st.idx];
  const metaHtml = renderCardMetaBar(w);

  // If in post-answer Reference Reveal (对照显词), show original word + original meaning cleanly
  if (st.reveal) {
    const rv = st.reveal;
    const toneCls = rv.grade === "near" ? "near" : (rv.ok ? "ok" : "err");
    const titleColor = rv.grade === "near" ? "var(--amber)" : (rv.ok ? "var(--green)" : "var(--red)");
    card.innerHTML = `
      ${metaHtml}
      <div class="reveal-box ${toneCls}">
        <div class="reveal-sub" style="color:${titleColor};font-weight:600">${rv.title}</div>
        <div class="reveal-word">${rv.word}</div>
        <div class="reveal-meaning">${rv.meaning}</div>
        <div class="reveal-sub">"${rv.example}"</div>
        ${rv.sub ? `<div class="reveal-sub" style="margin-top:4px">${rv.sub}</div>` : ""}
      </div>
      <div class="btn-row">
        <button class="btn primary" id="continueAfterRevealBtn">继续下一词 (Enter)</button>
        ${rv.canMarkNear ? `<button class="btn secondary" id="markNearBtn" style="color:var(--amber)">其实是近义词（标黄归档）</button>` : ""}
        <button class="btn secondary" onclick="speakWord('${rv.word}')">重播发音</button>
      </div>
    `;
    document.getElementById("continueAfterRevealBtn").onclick = continueAfterReveal;
    const markBtn = document.getElementById("markNearBtn");
    if (markBtn) {
      markBtn.onclick = async () => {
        await fetch("/api/imprecise", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ word_id: rv.wordId })
        });
        rv.grade = "near";
        rv.canMarkNear = false;
        rv.title = "已标记为近义词（黄色）· 归入「词义相近·需精准把握」栏";
        showFaceIdIsland(`已标黄 · ${rv.word}`, "amber");
        refreshBootstrap();
        renderStudy();
      };
    }
    return;
  }

  if (st.phase === 0) {
    // Stage 1: Learn
    card.innerHTML = `
      ${metaHtml}
      <div class="word-hero">${w.text}</div>
      <div class="phonetic">
        ${w.phonetic}
        <button class="btn secondary icon-only" onclick="speakWord('${w.text}')" title="播放发音">
          <svg class="sf-icon sm" viewBox="0 0 24 24"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
        </button>
      </div>
      <div class="meaning-hero">${w.meaning}</div>
      <div class="example-hero">"${w.example}"</div>
      <div class="btn-row">
        <button class="btn primary" id="learnNextBtn">记住了，下一个 (Space)</button>
      </div>
    `;
    document.getElementById("learnNextBtn").onclick = nextLearn;
  } else if (st.phase === 1) {
    // Stage 2: Erase word -> recall Chinese meaning (with Reference Reveal on submit!)
    card.innerHTML = `
      ${metaHtml}
      <div class="word-hero ${st.erased ? "erased" : ""}">${w.text}</div>
      <div class="phonetic">
        ${w.phonetic}
        <button class="btn secondary icon-only" onclick="speakWord('${w.text}')">
          <svg class="sf-icon sm" viewBox="0 0 24 24"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
        </button>
      </div>
      ${!st.erased
        ? `<div class="feedback-line">记住拼写与读音，按 Space 抹去原词并写出中文意思</div>
           <div class="btn-row"><button class="btn primary" id="eraseBtn">抹去单词，开始默写 (Space)</button></div>`
        : `<input id="meaningInput" class="meaning-input" placeholder="输入中文释义后按 Enter（提交后显示原词对照）" autocomplete="off" />
           <div class="btn-row">
             <button class="btn primary" id="submitMeaningBtn">提交并对照原词 (Enter)</button>
             <button class="btn secondary" id="skipMeaningBtn">忘了 · 看原词与释义</button>
           </div>`
      }
    `;
    if (!st.erased) {
      document.getElementById("eraseBtn").onclick = () => {
        SFX.keyClick();
        st.erased = true;
        renderStudy();
        document.getElementById("meaningInput")?.focus();
      };
    } else {
      const inp = document.getElementById("meaningInput");
      inp.focus();
      inp.onkeydown = e => { if (e.key === "Enter") { e.preventDefault(); submitMeaning(inp.value); } };
      document.getElementById("submitMeaningBtn").onclick = () => submitMeaning(inp.value);
      document.getElementById("skipMeaningBtn").onclick = () => {
        SFX.errorThud();
        st.recallMistakes[w.id] = (st.recallMistakes[w.id] || 0) + 2;
        st.combo = 0;
        scheduleInterleavedRequeue(w);
        st.reveal = {
          ok: false,
          title: "已加入穿插回炉队列（2–3 词后再次强化）",
          word: w.text,
          meaning: w.meaning,
          example: w.example,
          sub: "对照记住原词和中文意思后按 Enter 继续"
        };
        renderStudy();
      };
    }
  } else if (st.phase === 2) {
    // Stage 3: Meaning -> Spell English word with Progressive Scaffolding & Peek Original Word
    const lv = w.scaffold_level || 1;
    const len = w.text.length;
    const slotsHtml = [...w.text].map((ch, i) => {
      let cls = "slot";
      let display = "";
      if (i < st.typed.length) {
        cls += " typed";
        display = ch;
      } else if (i === st.typed.length) {
        cls += st.wrongIdx === i ? " wrong" : " current";
        if (st.peekWord || (lv === 1 && (i === 0 || i === len - 1)) || (lv === 2 && i === 0)) {
          display = ch;
          cls += " hint";
        }
      } else {
        if (st.peekWord || (lv === 1 && (i === 0 || i === len - 1)) || (lv === 2 && i === 0)) {
          display = ch;
          cls += " hint";
        }
      }
      return `<div class="${cls}">${display}</div>`;
    }).join("");

    card.innerHTML = `
      ${metaHtml}
      <div class="meaning-hero">${w.meaning}</div>
      <div class="phonetic">
        ${w.phonetic}
        <button class="btn secondary icon-only" onclick="speakWord('${w.text}')" title="发音提示">
          <svg class="sf-icon sm" viewBox="0 0 24 24"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
        </button>
      </div>
      <div class="letter-slots">${slotsHtml}</div>
      <div class="feedback-line">${st.peekWord ? `原词提示：${w.text}` : "直接盲拼英文单词 · 答完自动展示原词与原汉意对照"}</div>
      <div class="btn-row">
        <button class="btn secondary" id="peekBtn">${st.peekWord ? "隐藏原词" : "偷看原词 (Tab)"}</button>
        <button class="btn secondary" id="skipSpellBtn">跳过并对照原词</button>
      </div>
    `;
    document.getElementById("peekBtn").onclick = () => {
      st.peekWord = !st.peekWord;
      if (st.peekWord) st.mistakes++;
      renderStudy();
    };
    document.getElementById("skipSpellBtn").onclick = () => finishSpellWord(true);
  }
}

function nextLearn() {
  const st = state.study;
  SFX.keyClick();
  st.idx++;
  if (st.idx >= st.batch.length) {
    st.phase = 1;
    st.idx = 0;
    st.erased = false;
  }
  renderStudy();
  if (st.batch[st.idx]) speakWord(st.batch[st.idx].text);
}

async function submitMeaning(val) {
  const st = state.study;
  const w = st.batch[st.idx];
  let grade = "wrong";
  try {
    const res = await fetch("/api/evaluate-meaning", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ word_id: w.id, input: val })
    });
    const data = await res.json();
    grade = data.grade || "wrong";
  } catch {
    grade = matchChineseMeaning(w, val) ? "exact" : "wrong";
  }

  if (grade === "exact") {
    st.combo++;
    showFaceIdIsland(`释义精准 · ${w.text}`, "green");
    st.reveal = {
      ok: true,
      grade: "exact",
      wordId: w.id,
      title: `精准匹配（你的输入：${val.trim()}）`,
      word: w.text,
      meaning: w.meaning,
      example: w.example,
      sub: "已解除抹词，对照完整释义后按 Enter 继续"
    };
  } else if (grade === "near") {
    st.combo++;
    showFaceIdIsland(`词义相近 · 需精准把握`, "amber");
    st.reveal = {
      ok: true,
      grade: "near",
      wordId: w.id,
      title: `词义相近 · 需精准把握（你的输入：${val.trim()}）`,
      word: w.text,
      meaning: w.meaning,
      example: w.example,
      sub: "已自动记入错词本「🟡 词义相近·需精准把握」专栏，请对照标准词义细化理解"
    };
    refreshBootstrap();
  } else {
    SFX.errorThud();
    st.recallMistakes[w.id] = (st.recallMistakes[w.id] || 0) + 1;
    st.combo = 0;
    scheduleInterleavedRequeue(w);
    st.reveal = {
      ok: false,
      grade: "wrong",
      wordId: w.id,
      canMarkNear: Boolean(val && val.trim().length > 0),
      title: `未匹配（你的输入：${val.trim() || "空"}）· 已安排穿插回炉`,
      word: w.text,
      meaning: w.meaning,
      example: w.example,
      sub: "如果是合理近义词，可点下方「标黄归档」；否则按 Enter 继续稍后回炉抽考"
    };
  }
  renderStudy();
}

function continueAfterReveal() {
  const st = state.study;
  SFX.keyClick();
  st.reveal = null;
  st.peekWord = false;
  st.erased = false;
  st.typed = "";
  st.mistakes = 0;
  st.wrongIdx = -1;
  st.idx++;

  if (st.phase === 1 && st.idx >= st.batch.length) {
    st.phase = 2;
    st.idx = 0;
    st.wordStart = Date.now();
  } else if (st.phase === 2 && st.idx >= st.batch.length) {
    refreshBootstrap();
  } else {
    st.wordStart = Date.now();
  }
  renderStudy();
}

async function finishSpellWord(skipped) {
  const st = state.study;
  const w = st.batch[st.idx];
  const totalMistakes = st.mistakes + (st.recallMistakes[w.id] || 0);
  const elapsedMs = Date.now() - st.wordStart;

  const res = await fetch("/api/review", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      word_id: w.id,
      mistakes: totalMistakes,
      elapsed_ms: elapsedMs,
      word_len: w.text.length,
      skipped
    })
  });
  const data = await res.json();

  if (!skipped) {
    showFaceIdIsland(`${w.text} · FSRS ${data.rating}`);
    speakWord(w.text);
  } else {
    SFX.errorThud();
    scheduleInterleavedRequeue(w);
  }

  st.reveal = {
    ok: !skipped,
    title: skipped ? "已跳过 · 已加入错词本与穿插回炉" : `拼写通过 · FSRS 评级 ${data.rating}`,
    word: w.text,
    meaning: w.meaning,
    example: w.example,
    sub: `实时记忆留存率已充能至 ${data.retention}% · 下次最佳复习：${data.next_due}`
  };
  renderStudy();
}

// ================= VIEW 2: WEAK WORDS (DUAL COLUMN) =================
function renderWeakList() {
  const container = document.getElementById("weakList");
  const list = state.bootstrap?.weak_words || [];
  container.innerHTML = list.length
    ? list.map(item => `
        <div class="weak-row">
          <div>
            <strong style="font-size:15.5px;color:var(--red)">${item.word.text}</strong>
            <span style="color:var(--text-secondary);margin-left:8px;font-size:13.5px">${item.word.meaning}</span>
          </div>
          <div style="font-size:12px;color:var(--text-secondary)">遗忘 ${item.lapses} 次 · 留存 ${item.word.retention}%</div>
        </div>
      `).join("")
    : `<div style="text-align:center;padding:28px;color:var(--green);font-size:13.5px;font-weight:600">目前没有需要急救的遗忘词</div>`;

  const impEl = document.getElementById("impreciseList");
  const impList = state.bootstrap?.imprecise_words || [];
  impEl.innerHTML = impList.length
    ? impList.map(item => `
        <div class="weak-row">
          <div>
            <strong style="font-size:15.5px;color:var(--amber)">${item.word.text}</strong>
            <span style="color:var(--text-secondary);margin-left:8px;font-size:13.5px">${item.word.meaning}</span>
          </div>
          <div style="font-size:12px;color:var(--amber)">近义偏差 ${item.imprecise_count} 次</div>
        </div>
      `).join("")
    : `<div style="text-align:center;padding:28px;color:var(--text-secondary);font-size:13.5px">暂无词义偏差记录（写汉意触发近义词时会自动归入此栏）</div>`;
}

document.getElementById("startWeakBtn").onclick = () => {
  const list = (state.bootstrap?.weak_words || []).map(x => x.word);
  if (!list.length) return;
  switchView("study");
  startStudyBatch(list);
};

document.getElementById("startImpreciseBtn").onclick = () => {
  const list = (state.bootstrap?.imprecise_words || []).map(x => x.word);
  if (!list.length) return;
  switchView("study");
  startStudyBatch(list);
};

// ================= VIEW 3: MATCH GAME =================
function initMatchGame() {
  clearInterval(state.match.timerId);
  const pool = [...state.deckWords].sort(() => Math.random() - 0.5).slice(0, 5);
  state.match = {
    left: pool,
    right: [...pool].sort(() => Math.random() - 0.5),
    matched: new Set(),
    selLeft: -1,
    mistakes: 0,
    start: Date.now(),
    timerId: setInterval(() => {
      if (state.view === "match" && state.match.matched.size < state.match.left.length) {
        document.getElementById("matchTimer").textContent = `${((Date.now() - state.match.start) / 1000).toFixed(1)}s`;
      }
    }, 100)
  };
  renderMatchBoard();
}

function renderMatchBoard() {
  const m = state.match;
  document.getElementById("matchMistakes").textContent = `失误 ${m.mistakes}`;
  const board = document.getElementById("matchBoard");
  if (m.left.length && m.matched.size === m.left.length) {
    const sec = ((Date.now() - m.start) / 1000).toFixed(1);
    board.innerHTML = `<div style="grid-column:1/-1;text-align:center;padding:42px">
      <div class="word-hero" style="font-size:34px;color:var(--green)">全部消除 · ${sec} 秒</div>
      <p style="color:var(--text-secondary);margin:10px 0 20px">本局失误 ${m.mistakes} 次</p>
      <button class="btn primary" onclick="initMatchGame()">再来一局</button>
    </div>`;
    return;
  }
  const leftHtml = m.left.map((w, i) => `
    <div class="match-tile ${m.matched.has(w.id) ? "matched" : ""} ${m.selLeft === i ? "selected" : ""}" onclick="selectMatchLeft(${i})">
      <span class="key-cap">${i + 1}</span> <strong>${w.text}</strong>
    </div>
  `).join("");
  const rightHtml = m.right.map((w, i) => `
    <div class="match-tile ${m.matched.has(w.id) ? "matched" : ""}" onclick="tryMatchRight(${i})">
      <span class="key-cap">${String.fromCharCode(97 + i)}</span> <span>${w.meaning}</span>
    </div>
  `).join("");
  board.innerHTML = `<div class="match-col">${leftHtml}</div><div class="match-col">${rightHtml}</div>`;
}

window.selectMatchLeft = i => {
  const m = state.match;
  if (!m.left[i] || m.matched.has(m.left[i].id)) return;
  SFX.keyClick();
  m.selLeft = i;
  renderMatchBoard();
};

window.tryMatchRight = i => {
  const m = state.match;
  if (m.selLeft < 0 || !m.right[i] || m.matched.has(m.right[i].id)) return;
  const lw = m.left[m.selLeft];
  const rw = m.right[i];
  if (lw.id === rw.id) {
    m.matched.add(lw.id);
    m.selLeft = -1;
    showFaceIdIsland(`配对消除 · ${lw.text}`);
  } else {
    SFX.errorThud();
    m.mistakes++;
    m.selLeft = -1;
  }
  renderMatchBoard();
};

document.getElementById("restartMatchBtn").onclick = initMatchGame;

// ================= VIEW 4: 3-MIN RUSH & LEADERBOARDS =================
function startRush() {
  clearInterval(state.rush.timerId);
  const pool = [...state.deckWords].sort(() => Math.random() - 0.5);
  state.rush = {
    active: true, pool, idx: 0, typed: "", wrong: false, score: 0, combo: 0, totalKeys: 0, goodKeys: 0,
    endAt: Date.now() + 180_000,
    timerId: setInterval(() => {
      const rem = Math.max(0, state.rush.endAt - Date.now());
      const mm = String(Math.floor(rem / 60000)).padStart(2, "0");
      const ss = String(Math.floor((rem % 60000) / 1000)).padStart(2, "0");
      document.getElementById("rushTimer").textContent = `${mm}:${ss}`;
      if (rem <= 0) finishRush();
    }, 200)
  };
  renderRushArena();
}

async function finishRush() {
  if (!state.rush.active) return;
  state.rush.active = false;
  clearInterval(state.rush.timerId);
  const acc = state.rush.totalKeys ? (state.rush.goodKeys / state.rush.totalKeys) * 100 : 100;
  await fetch("/api/rush", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ score: state.rush.score, accuracy: acc, deck: state.deckId })
  });
  showFaceIdIsland(`冲榜结算 · ${state.rush.score} 题`);
  await refreshBootstrap();
  renderRushArena();
}

function renderRushArena() {
  const r = state.rush;
  document.getElementById("rushScore").textContent = `${r.score} 题`;
  const arena = document.getElementById("rushArena");
  if (!r.active) {
    arena.innerHTML = `
      <div class="meaning-hero">3 分钟极限拼写冲榜</div>
      <div class="feedback-line">答对越多排名越高，成绩自动计入下方双排行榜</div>
      <button class="btn primary" onclick="startRush()">开始 3 分钟冲榜</button>
    `;
    return;
  }
  const w = r.pool[r.idx % r.pool.length];
  const slots = [...w.text].map((ch, i) => {
    let cls = "slot";
    let d = "";
    if (i < r.typed.length) { cls += " typed"; d = ch; }
    else if (i === r.typed.length) { cls += r.wrong ? " wrong" : " current"; }
    return `<div class="${cls}">${d}</div>`;
  }).join("");

  arena.innerHTML = `
    <div class="meaning-hero">${w.meaning}</div>
    <div class="letter-slots">${slots}</div>
    <div class="btn-row">
      <button class="btn secondary" onclick="skipRushWord()">跳过</button>
      <button class="btn secondary" onclick="finishRush()">提前交卷</button>
    </div>
  `;
}

window.skipRushWord = () => { state.rush.idx++; state.rush.typed = ""; state.rush.combo = 0; renderRushArena(); };

function renderLeaderboards() {
  const rb = state.bootstrap?.rush_board || [];
  document.getElementById("rushBoardList").innerHTML = rb.length
    ? rb.map((r, i) => `<div class="lb-row"><span>#${i + 1} ${r.player}</span><strong style="color:var(--green)">${r.score} 题 · ${r.accuracy.toFixed(0)}%</strong></div>`).join("")
    : `<div class="feedback-line">暂无冲榜记录</div>`;

  const mb = state.bootstrap?.mastery_board || [];
  document.getElementById("masteryBoardList").innerHTML = mb.length
    ? mb.map((r, i) => `<div class="lb-row"><span>#${i + 1} ${r.player}</span><strong style="color:var(--blue)">${r.memorized} 词</strong></div>`).join("")
    : `<div class="feedback-line">完成学习后自动上榜</div>`;
}

// ================= VIEW 5: DASHBOARD + LIVE MEMORY DECAY BARS =================
function renderDashboard() {
  const b = state.bootstrap;
  if (!b) return;
  document.getElementById("dashStats").innerHTML = `
    <div class="stat-box"><div class="stat-lbl">累计记忆词数</div><div class="stat-val" style="color:var(--green)">${b.memorized}</div></div>
    <div class="stat-box"><div class="stat-lbl">今日待复习</div><div class="stat-val" style="color:var(--amber)">${b.forecast_7d[0]}</div></div>
    <div class="stat-box"><div class="stat-lbl">待急救薄弱词</div><div class="stat-val" style="color:var(--red)">${b.weak_words.length}</div></div>
  `;

  const decayEl = document.getElementById("decayList");
  const decay = b.decay_words || [];
  decayEl.innerHTML = decay.length
    ? decay.slice(0, 8).map(w => `
        <div class="decay-row">
          <div>
            <strong>${w.text}</strong>
            <span style="color:var(--text-secondary);margin-left:10px;font-size:13px">${w.meaning}</span>
          </div>
          <div class="decay-bar-wrap">
            <div class="decay-track wide">
              <div class="decay-fill" style="width:${w.retention}%;background:${retentionColor(w.retention)}"></div>
            </div>
            <span style="font-size:12.5px;font-weight:600;color:${retentionColor(w.retention)};width:38px;text-align:right">${w.retention}%</span>
          </div>
        </div>
      `).join("")
    : `<div class="feedback-line">完成任意一轮学习后，这里会实时展示每个词的 FSRS 记忆留存率血条。</div>`;

  const labels = ["今天", "明天", "+2天", "+3天", "+4天", "+5天", "+6天"];
  const maxVal = Math.max(1, ...b.forecast_7d);
  document.getElementById("forecastChart").innerHTML = b.forecast_7d.map((cnt, i) => `
    <div class="bar-col">
      <div class="bar-cnt">${cnt}</div>
      <div class="bar-fill" style="height:${Math.max(6, (cnt / maxVal) * 100)}px"></div>
      <div class="bar-lbl">${labels[i]}</div>
    </div>
  `).join("");

  document.getElementById("heatmapGrid").innerHTML = b.heatmap_14d.map(c => {
    const lvl = c.count === 0 ? "" : c.count < 5 ? "heat-1" : c.count < 15 ? "heat-2" : "heat-3";
    return `<div class="heat-cell ${lvl}" title="${c.date}: ${c.count}次">${c.date.slice(8)}</div>`;
  }).join("");
}

// ================= GLOBAL KEYBOARD HANDLER =================
window.addEventListener("keydown", e => {
  if (e.target.tagName === "INPUT" || e.target.tagName === "SELECT") return;

  if (state.view === "study") {
    const st = state.study;
    if (st.reveal && (e.key === "Enter" || e.key === " ")) {
      e.preventDefault(); continueAfterReveal(); return;
    }
    if (!st.batch.length || st.idx >= st.batch.length) return;
    if (st.phase === 0 && (e.key === " " || e.key === "Enter")) {
      e.preventDefault(); nextLearn(); return;
    }
    if (st.phase === 1 && !st.erased && (e.key === " " || e.key === "Enter")) {
      e.preventDefault(); SFX.keyClick(); st.erased = true; renderStudy(); document.getElementById("meaningInput")?.focus(); return;
    }
    if (st.phase === 2) {
      const w = st.batch[st.idx];
      if (e.key === "Tab") { e.preventDefault(); st.peekWord = !st.peekWord; if (st.peekWord) st.mistakes++; renderStudy(); return; }
      if (e.key === "Backspace") { st.typed = st.typed.slice(0, -1); st.wrongIdx = -1; renderStudy(); return; }
      if (e.key.length === 1 && /^[a-zA-Z-]$/.test(e.key)) {
        const expected = w.text[st.typed.length];
        if (e.key.toLowerCase() === expected.toLowerCase()) {
          SFX.keyClick();
          st.typed += expected;
          st.wrongIdx = -1;
          st.combo++;
          if (st.typed.length === w.text.length) finishSpellWord(false);
          else renderStudy();
        } else {
          SFX.errorThud();
          st.mistakes++;
          st.combo = 0;
          st.wrongIdx = st.typed.length;
          renderStudy();
        }
      }
    }
  } else if (state.view === "match") {
    if (e.key >= "1" && e.key <= "5") selectMatchLeft(Number(e.key) - 1);
    else if (e.key >= "a" && e.key <= "e") tryMatchRight(e.key.charCodeAt(0) - 97);
  } else if (state.view === "rush" && state.rush.active) {
    const r = state.rush;
    const w = r.pool[r.idx % r.pool.length];
    if (e.key === "Backspace") { r.typed = r.typed.slice(0, -1); r.wrong = false; renderRushArena(); return; }
    if (e.key.length === 1 && /^[a-zA-Z-]$/.test(e.key)) {
      r.totalKeys++;
      const expected = w.text[r.typed.length];
      if (e.key.toLowerCase() === expected.toLowerCase()) {
        SFX.keyClick();
        r.goodKeys++;
        r.typed += expected;
        r.wrong = false;
        r.combo++;
        if (r.typed.length === w.text.length) {
          r.score++;
          r.idx++;
          r.typed = "";
          showFaceIdIsland(`+1 题 · 累计 ${r.score}`);
        }
        renderRushArena();
      } else {
        SFX.errorThud();
        r.wrong = true;
        r.combo = 0;
        renderRushArena();
      }
    }
  }
});

(async function init() {
  await refreshBootstrap();
  await loadDeck("daily");
})();
