const STATUS = { inProgress: 0, won: 1, lost: 2 };
const STATE = { closed: 0, open: 1, flagged: 2 };
const PRESETS = { width: 9, height: 9, mines: 10 };

let game = null;
let preset = { ...PRESETS };
let startedAt = 0;
let timerId = null;

function choose(btn) {
    preset = {
        width: Number(btn.dataset.width),
        height: Number(btn.dataset.height),
        mines: Number(btn.dataset.mines),
    };
    document.querySelectorAll('.difficulty').forEach((item) => item.classList.remove('active'));
    btn.classList.add('active');
    startGame();
}

function restart() {
    startGame();
}

async function startGame() {
    const player = document.getElementById('player').value.trim();
    if (!player) {
        showError('Введите имя игрока');
        return;
    }

    try {
        game = await api('/games', 'POST', {
            width: preset.width,
            height: preset.height,
            mines: preset.mines,
            player: player,
        });
        startedAt = Date.now();
        startTimer();
        render();
    } catch (e) {
        game = null;
        stopTimer();
        render();
    }
}

async function openCell(x, y) {
    if (!game || game.status !== STATUS.inProgress) return;
    try {
        game = await api(`/games/${game.id}/open`, 'POST', { x, y });
        render();
    } catch (e) {
        render();
    }
}

async function flagCell(x, y) {
    if (!game || game.status !== STATUS.inProgress) return;
    try {
        game = await api(`/games/${game.id}/flag`, 'POST', { x, y });
        render();
    } catch (e) {
        render();
    }
}

async function showStats() {
    const player = document.getElementById('statsPlayer').value.trim();
    if (!player) {
        showError('Введите имя игрока');
        return;
    }

    try {
        const stats = await api(`/games/stats/${encodeURIComponent(player)}`, 'GET');
        renderStats(stats);
    } catch (e) {
        document.getElementById('stats').textContent = 'Не удалось загрузить статистику';
    }
}

function renderStats(stats) {
    const box = document.getElementById('stats');
    box.innerHTML = '';
    const grid = document.createElement('div');
    grid.className = 'stats-grid';

    [
        ['Игрок', stats.player],
        ['Игры', stats.games],
        ['Победы', stats.won],
        ['Поражения', stats.lost],
    ].forEach(([label, value]) => {
        const item = document.createElement('div');
        item.className = 'stat';
        const caption = document.createElement('span');
        caption.textContent = label;
        const number = document.createElement('strong');
        number.textContent = value;
        item.append(caption, number);
        grid.appendChild(item);
    });

    box.appendChild(grid);
}

async function api(url, method, body) {
    const opts = body
        ? { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
        : { method };

    const res = await fetch(url, opts);
    const text = await res.text();
    if (!res.ok) {
        let message = text;
        try {
            message = JSON.parse(text).message || text;
        } catch (e) {}
        showError(message);
        throw Object.assign(new Error(message), { status: res.status });
    }

    hideError();
    return JSON.parse(text);
}

function startTimer() {
    stopTimer();
    tick();
    timerId = setInterval(tick, 250);
}

function stopTimer() {
    if (timerId) {
        clearInterval(timerId);
        timerId = null;
    }
}

function tick() {
    if (!game) {
        document.getElementById('timer').textContent = '00:00';
        return;
    }
    if (game.status !== STATUS.inProgress) return;

    const seconds = Math.floor((Date.now() - startedAt) / 1000);
    const minutes = String(Math.floor(seconds / 60)).padStart(2, '0');
    const rest = String(seconds % 60).padStart(2, '0');
    document.getElementById('timer').textContent = `${minutes}:${rest}`;
}

function showError(message) {
    const box = document.getElementById('error');
    box.textContent = message;
    box.style.display = 'block';
}

function hideError() {
    document.getElementById('error').style.display = 'none';
}

function render() {
    const statusBox = document.getElementById('status');
    statusBox.className = 'status';
    document.getElementById('moves').textContent = game ? game.moves : 0;

    let flags = 0;
    if (game) {
        flags = game.cells.filter((cell) => cell.state === STATE.flagged).length;
    }
    document.getElementById('flags').textContent = flags;
    document.getElementById('minesLeft').textContent = game ? Math.max(0, game.mines - flags) : '—';

    if (!game) {
        statusBox.textContent = 'Готов к игре';
        clearBoard();
        return;
    }

    if (game.status === STATUS.won) {
        statusBox.classList.add('won');
        statusBox.textContent = 'Победа!';
        stopTimer();
    } else if (game.status === STATUS.lost) {
        statusBox.classList.add('lost');
        statusBox.textContent = 'Поражение';
        stopTimer();
    } else {
        statusBox.classList.add('playing');
        statusBox.textContent = 'Игра идёт';
    }

    drawBoard();
}

function clearBoard() {
    document.getElementById('grid').innerHTML = '';
}

function drawBoard() {
    const grid = document.getElementById('grid');
    const boardWidth = document.querySelector('.board-card').clientWidth - 44;
    const gap = 4;
    let size = Math.floor((boardWidth - (game.width - 1) * gap) / game.width);
    size = Math.max(16, Math.min(34, size));
    grid.style.setProperty('--cell', `${size}px`);
    grid.style.gridTemplateColumns = `repeat(${game.width}, var(--cell))`;
    grid.innerHTML = '';

    for (let y = 0; y < game.height; y++) {
        for (let x = 0; x < game.width; x++) {
            const cell = game.cells[y * game.width + x];
            const el = document.createElement('div');
            el.className = 'cell';

            if (cell.state === STATE.open) {
                el.classList.add('open');
                if (cell.mine) {
                    el.classList.add('mine');
                    el.textContent = '💣';
                } else if (cell.minesNear > 0) {
                    el.textContent = cell.minesNear;
                    el.dataset.n = cell.minesNear;
                }
            } else if (cell.state === STATE.flagged) {
                el.classList.add('flag');
                el.textContent = '🚩';
            } else if (game.status !== STATUS.inProgress && cell.mine) {
                el.classList.add('open', 'mine');
                el.textContent = '💣';
            }

            el.addEventListener('click', () => openCell(x, y));
            el.addEventListener('contextmenu', (event) => {
                event.preventDefault();
                flagCell(x, y);
            });
            grid.appendChild(el);
        }
    }
}

window.addEventListener('resize', () => {
    if (game) drawBoard();
});

document.querySelector('.difficulty').classList.add('active');
