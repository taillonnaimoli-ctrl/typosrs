// Web Audio API Synthesizer (Zero external audio files!)
const SFX = {
  ctx: null,
  enabled() {
    return document.getElementById("sfxToggle")?.checked ?? true;
  },
  ensureCtx() {
    if (!this.ctx) {
      const AudioCtx = window.AudioContext || window.webkitAudioContext;
      this.ctx = new AudioCtx();
    }
    if (this.ctx.state === "suspended") this.ctx.resume();
  },
  // Crisp mechanical keystroke click
  keyClick() {
    if (!this.enabled()) return;
    this.ensureCtx();
    const now = this.ctx.currentTime;
    const osc = this.ctx.createOscillator();
    const gain = this.ctx.createGain();
    osc.type = "triangle";
    osc.frequency.setValueAtTime(520, now);
    osc.frequency.exponentialRampToValueAtTime(160, now + 0.035);
    gain.gain.setValueAtTime(0.14, now);
    gain.gain.exponentialRampToValueAtTime(0.001, now + 0.04);
    osc.connect(gain).connect(this.ctx.destination);
    osc.start(now);
    osc.stop(now + 0.045);
  },
  // Soft tactile thud on wrong key
  errorThud() {
    if (!this.enabled()) return;
    this.ensureCtx();
    const now = this.ctx.currentTime;
    const osc = this.ctx.createOscillator();
    const gain = this.ctx.createGain();
    osc.type = "sine";
    osc.frequency.setValueAtTime(140, now);
    osc.frequency.exponentialRampToValueAtTime(65, now + 0.11);
    gain.gain.setValueAtTime(0.22, now);
    gain.gain.exponentialRampToValueAtTime(0.001, now + 0.12);
    osc.connect(gain).connect(this.ctx.destination);
    osc.start(now);
    osc.stop(now + 0.13);
  },
  // Apple Face ID-inspired two-tone crystalline success chime
  faceIdSuccess() {
    if (!this.enabled()) return;
    this.ensureCtx();
    const now = this.ctx.currentTime;
    [880, 1318.5].forEach((freq, i) => {
      const osc = this.ctx.createOscillator();
      const gain = this.ctx.createGain();
      osc.type = "sine";
      const t0 = now + i * 0.075;
      osc.frequency.setValueAtTime(freq, t0);
      gain.gain.setValueAtTime(0.001, t0);
      gain.gain.linearRampToValueAtTime(0.16, t0 + 0.015);
      gain.gain.exponentialRampToValueAtTime(0.001, t0 + 0.28);
      osc.connect(gain).connect(this.ctx.destination);
      osc.start(t0);
      osc.stop(t0 + 0.3);
    });
  }
};

let faceIdTimer = null;
function showFaceIdToast(label = "掌握 +1") {
  const el = document.getElementById("faceIdOverlay");
  const txt = document.getElementById("faceIdLabel");
  txt.textContent = label;
  // Reset SVG stroke animation cleanly
  const svg = el.querySelector("svg");
  const clone = svg.cloneNode(true);
  svg.replaceWith(clone);
  el.classList.remove("hidden");
  SFX.faceIdSuccess();
  clearTimeout(faceIdTimer);
  faceIdTimer = setTimeout(() => el.classList.add("hidden"), 1150);
}

async function speakWord(word) {
  if (!word) return;
  fetch(`/api/speak?word=${encodeURIComponent(word)}`).catch(() => {});
}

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
    typed: "",
    wrongIdx: -1,
    mistakes: 0,
    recallMistakes: {},
    combo: 0,
    wordStart: 0,
    feedback: "",
    feedbackType: ""
  },
  match: {
    left: [],
    right: [],
    matched: new Set(),
    selLeft: -1,
    mistakes: 0,
    start: 0,
    timerId: null
  },
  rush: {
    active: false,
    pool: [],
    idx: 0,
    typed: "",
    wrong: false,
    score: 0,
    combo: 0,
    totalKeys: 0,
    goodKeys: 0,
    endAt: 0,
    timerId: null
  }
};

// Bootstrap & API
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
  document.getElementById("weakBadge").textContent = state.bootstrap.weak_words.length;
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

// Navigation
document.querySelectorAll(".nav-btn").forEach(btn => {
  btn.addEventListener("click", () => switchView(btn.dataset.view));
});

function switchView(name) {
  state.view = name;
  document.querySelectorAll(".nav-btn").forEach(b => b.classList.toggle("active", b.dataset.view === name));
  document.querySelectorAll(".view").forEach(v => v.classList.toggle("active", v.id === `view-${name}`));
  if (name === "match" && state.match.left.length === 0) initMatchGame();
  if (name === "dashboard" || name === "weak" || name === "rush") refreshBootstrap();
}

document.getElementById("deckSelect").addEventListener("change", e => loadDeck(e.target.value));

// ================= VIEW 1: STUDY (3 PHASES) =================
function startStudyBatch(words) {
  state.study = {
    batch: words.slice(0, 5),
    phase: 0,
    idx: 0,
    erased: false,
    typed: "",
    wrongIdx: -1,
    mistakes: 0,
    recallMistakes: {},
    combo: 0,
    wordStart: Date.now(),
    feedback: "",
    feedbackType: ""
  };
  renderStudy();
  if (state.study.batch[0]) speakWord(state.study.batch[0].text);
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

function renderStudy() {
  const st = state.study;
  document.querySelectorAll(".pill").forEach(p => {
    const ph = Number(p.dataset.phase);
    p.classList.toggle("active", ph === st.phase);
    p.classList.toggle("done", ph < st.phase);
  });
  document.getElementById("studyProgress").textContent = `${Math.min(st.idx + 1, st.batch.length)} / ${st.batch.length}`;
  document.getElementById("studyCombo").textContent = `🔥 ${st.combo} 连击`;

  const card = document.getElementById("studyCard");
  if (!st.batch.length) {
    card.innerHTML = `<div class="meaning-hero">本组词汇已全部完成 🎉</div><button class="btn primary" onclick="loadDeck(state.deckId)">再来一组</button>`;
    return;
  }

  const w = st.batch[st.idx];

  if (st.phase === 0) {
    // Phase 1: Learn
    card.innerHTML = `
      <div class="word-hero">${w.text}</div>
      <div class="phonetic">${w.phonetic} <button class="btn ghost" style="padding:4px 10px" onclick="speakWord('${w.text}')">🔊</button></div>
      <div class="meaning-hero">${w.meaning}</div>
      <div class="example-hero">"${w.example}"</div>
      <div class="btn-row">
        <button class="btn primary" id="learnNextBtn">记住了，下一个 (Space)</button>
      </div>
    `;
    document.getElementById("learnNextBtn").onclick = nextLearn;
  } else if (st.phase === 1) {
    // Phase 2: Erase word -> write Chinese meaning
    card.innerHTML = `
      <div class="word-hero ${st.erased ? "erased" : ""}">${w.text}</div>
      <div class="phonetic">${w.phonetic} <button class="btn ghost" style="padding:4px 10px" onclick="speakWord('${w.text}')">🔊</button></div>
      ${!st.erased
        ? `<div class="feedback-line">看一眼这个词，准备好后把它抹去并写出中文意思</div>
           <div class="btn-row"><button class="btn primary" id="eraseBtn">抹去单词，开始默写 (Space)</button></div>`
        : `<input id="meaningInput" class="meaning-input" placeholder="输入中文释义关键词后按 Enter" autocomplete="off" />
           <div class="feedback-line ${st.feedbackType}">${st.feedback}</div>
           <div class="btn-row">
             <button class="btn primary" id="submitMeaningBtn">提交答案 (Enter)</button>
             <button class="btn ghost" id="skipMeaningBtn">忘了 / 看答案</button>
           </div>`
      }
    `;
    if (!st.erased) {
      document.getElementById("eraseBtn").onclick = () => {
        SFX.keyClick();
        st.erased = true;
        st.feedback = "";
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
        st.feedback = `参考释义：${w.meaning}`;
        st.feedbackType = "err";
        setTimeout(() => advanceRecall(), 850);
        renderStudy();
      };
    }
  } else if (st.phase === 2) {
    // Phase 3: Meaning -> Spell English word
    const slotsHtml = [...w.text].map((ch, i) => {
      let cls = "slot";
      let display = "";
      if (i < st.typed.length) { cls += " typed"; display = ch; }
      else if (i === st.typed.length) { cls += st.wrongIdx === i ? " wrong" : " current"; }
      return `<div class="${cls}">${display}</div>`;
    }).join("");

    card.innerHTML = `
      <div class="meaning-hero">${w.meaning}</div>
      <div class="phonetic">${w.phonetic} <button class="btn ghost" style="padding:4px 10px" onclick="speakWord('${w.text}')">🔊 发音提示</button></div>
      <div class="letter-slots">${slotsHtml}</div>
      <div class="feedback-line ${st.feedbackType}">${st.feedback || "直接在键盘上盲拼出英文单词"}</div>
      <div class="btn-row">
        <button class="btn ghost" id="skipSpellBtn">跳过此词（记入错词本）</button>
      </div>
    `;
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

function submitMeaning(val) {
  const st = state.study;
  const w = st.batch[st.idx];
  if (matchChineseMeaning(w, val)) {
    st.combo++;
    showFaceIdToast(`释义正确 · ${w.text}`);
    advanceRecall();
  } else {
    SFX.errorThud();
    st.recallMistakes[w.id] = (st.recallMistakes[w.id] || 0) + 1;
    st.combo = 0;
    st.feedback = "未匹配到核心释义，再试一次或点「忘了」";
    st.feedbackType = "err";
    renderStudy();
  }
}

function advanceRecall() {
  const st = state.study;
  st.idx++;
  st.erased = false;
  st.feedback = "";
  if (st.idx >= st.batch.length) {
    st.phase = 2;
    st.idx = 0;
    st.typed = "";
    st.mistakes = 0;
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
    showFaceIdToast(`${w.text} · FSRS ${data.rating}`);
    speakWord(w.text);
  } else {
    SFX.errorThud();
  }

  st.idx++;
  st.typed = "";
  st.mistakes = 0;
  st.wrongIdx = -1;
  st.wordStart = Date.now();

  if (st.idx >= st.batch.length) {
    await refreshBootstrap();
    const card = document.getElementById("studyCard");
    card.innerHTML = `
      <div class="word-hero" style="font-size:38px;color:var(--green)">🎉 本组 3 阶段学习完成！</div>
      <div class="feedback-line">已写入 FSRS 记忆曲线调度 · 下次复习时间已自动安排</div>
      <div class="btn-row">
        <button class="btn primary" onclick="loadDeck(state.deckId)">继续下一组</button>
        <button class="btn ghost" onclick="switchView('match')">玩一局词义连连看巩固</button>
        <button class="btn ghost" onclick="switchView('dashboard')">查看记忆仪表盘</button>
      </div>
    `;
    return;
  }
  renderStudy();
}

// ================= VIEW 2: WEAK WORDS =================
function renderWeakList() {
  const container = document.getElementById("weakList");
  const list = state.bootstrap?.weak_words || [];
  if (!list.length) {
    container.innerHTML = `<div style="text-align:center;padding:30px;color:var(--green)">太稳了！目前没有需要急救的错词。</div>`;
    return;
  }
  container.innerHTML = list.map(item => `
    <div class="weak-row">
      <div>
        <strong style="font-size:17px;color:var(--red)">${item.word.text}</strong>
        <span style="color:var(--muted);margin-left:10px">${item.word.meaning}</span>
      </div>
      <div style="font-size:12px;color:var(--muted)">遗忘 ${item.lapses} 次 · 难度 ${item.difficulty.toFixed(1)}</div>
    </div>
  `).join("");
}

document.getElementById("startWeakBtn").onclick = () => {
  const list = (state.bootstrap?.weak_words || []).map(x => x.word);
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
    board.innerHTML = `<div style="grid-column:1/-1;text-align:center;padding:40px">
      <div class="word-hero" style="font-size:36px;color:var(--green)">⚡ 全部消除！${sec} 秒</div>
      <p style="color:var(--muted);margin:12px 0 20px">失误 ${m.mistakes} 次</p>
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
    showFaceIdToast(`消除 · ${lw.text}`);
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
    active: true,
    pool,
    idx: 0,
    typed: "",
    wrong: false,
    score: 0,
    combo: 0,
    totalKeys: 0,
    goodKeys: 0,
    endAt: Date.now() + 180_000,
    timerId: setInterval(() => {
      const rem = Math.max(0, state.rush.endAt - Date.now());
      const m = String(Math.floor(rem / 60000)).padStart(2, "0");
      const s = String(Math.floor((rem % 60000) / 1000)).padStart(2, "0");
      document.getElementById("rushTimer").textContent = `${m}:${s}`;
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
  showFaceIdToast(`冲榜结算：${state.rush.score} 题`);
  await refreshBootstrap();
  renderRushArena();
}

function renderRushArena() {
  const r = state.rush;
  document.getElementById("rushScore").textContent = `${r.score} 题`;
  const arena = document.getElementById("rushArena");
  if (!r.active) {
    arena.innerHTML = `
      <div class="meaning-hero">3 分钟内看中文拼英文，挑战答对题数极限！</div>
      <div class="feedback-line">每次冲榜成绩会自动写入下方排行榜</div>
      <button class="btn primary" onclick="startRush()">🚀 开始 3 分钟冲榜</button>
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
      <button class="btn ghost" onclick="skipRushWord()">跳过</button>
      <button class="btn ghost" onclick="finishRush()">提前交卷</button>
    </div>
  `;
}

window.skipRushWord = () => {
  state.rush.idx++;
  state.rush.typed = "";
  state.rush.combo = 0;
  renderRushArena();
};

function renderLeaderboards() {
  const rb = state.bootstrap?.rush_board || [];
  document.getElementById("rushBoardList").innerHTML = rb.length
    ? rb.map((r, i) => `<div class="lb-row"><span>#${i + 1} ${r.player}</span><strong style="color:var(--green)">${r.score} 题 (${r.accuracy.toFixed(0)}%)</strong></div>`).join("")
    : `<div class="feedback-line">暂无冲榜记录</div>`;

  const mb = state.bootstrap?.mastery_board || [];
  document.getElementById("masteryBoardList").innerHTML = mb.length
    ? mb.map((r, i) => `<div class="lb-row"><span>#${i + 1} ${r.player}</span><strong style="color:var(--amber)">${r.memorized} 词</strong></div>`).join("")
    : `<div class="feedback-line">完成任意学习即可上榜</div>`;
}

// ================= VIEW 5: DASHBOARD =================
function renderDashboard() {
  const b = state.bootstrap;
  if (!b) return;
  document.getElementById("dashStats").innerHTML = `
    <div class="stat-box"><div class="stat-lbl">累计记忆词数</div><div class="stat-val" style="color:var(--green)">${b.memorized}</div></div>
    <div class="stat-box"><div class="stat-lbl">今日待复习</div><div class="stat-val" style="color:var(--amber)">${b.forecast_7d[0]}</div></div>
    <div class="stat-box"><div class="stat-lbl">待急救薄弱词</div><div class="stat-val" style="color:var(--red)">${b.weak_words.length}</div></div>
  `;

  const labels = ["今天", "明天", "+2天", "+3天", "+4天", "+5天", "+6天"];
  const maxVal = Math.max(1, ...b.forecast_7d);
  document.getElementById("forecastChart").innerHTML = b.forecast_7d.map((cnt, i) => `
    <div class="bar-col">
      <div class="bar-cnt">${cnt}</div>
      <div class="bar-fill" style="height:${Math.max(8, (cnt / maxVal) * 110)}px"></div>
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
    if (!st.batch.length) return;
    if (st.phase === 0 && (e.key === " " || e.key === "Enter")) {
      e.preventDefault(); nextLearn(); return;
    }
    if (st.phase === 1 && !st.erased && (e.key === " " || e.key === "Enter")) {
      e.preventDefault(); SFX.keyClick(); st.erased = true; renderStudy(); document.getElementById("meaningInput")?.focus(); return;
    }
    if (st.phase === 2) {
      const w = st.batch[st.idx];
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
          showFaceIdToast(`+1 题 · 累计 ${r.score}`);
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

// Init
(async function init() {
  await refreshBootstrap();
  await loadDeck("daily");
})();
