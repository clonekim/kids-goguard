// API 엔드포인트
const API = {
    uptime: '/api/uptime',
    processes: '/api/processes',
    shutdown: '/api/shutdown',
    reboot: '/api/reboot',
    ws: 'ws://' + window.location.host + '/ws'
};

// DOM 요소
const elements = {
    uptime: document.getElementById('uptime'),
    processCount: document.getElementById('process-count'),
    processes: document.getElementById('processes'),
    logs: document.getElementById('logs'),
    search: document.getElementById('search'),
    shutdownBtn: document.getElementById('shutdown-btn'),
    rebootBtn: document.getElementById('reboot-btn')
};

let allProcesses = [];
let ws = null;

// 초기화
document.addEventListener('DOMContentLoaded', () => {
    console.log('🚀 System Monitor loaded');

    // 데이터 갱신
    updateUptime();
    updateProcesses();

    // 주기적 갱신 (5초)
    setInterval(updateUptime, 5000);
    setInterval(updateProcesses, 5000);

    // 이벤트 리스너
    elements.search.addEventListener('input', filterProcesses);
    elements.shutdownBtn.addEventListener('click', confirmShutdown);
    elements.rebootBtn.addEventListener('click', confirmReboot);

    // WebSocket 연결
    connectWebSocket();
});

// 시스템 가동시간 갱신
async function updateUptime() {
    try {
        const response = await fetch(API.uptime);
        const data = await response.json();
        const seconds = data.uptime_seconds;

        const days = Math.floor(seconds / 86400);
        const hours = Math.floor((seconds % 86400) / 3600);
        const mins = Math.floor((seconds % 3600) / 60);

        const uptimeStr = days > 0
            ? `${days}d ${hours}h ${mins}m`
            : `${hours}h ${mins}m`;

        elements.uptime.textContent = uptimeStr;
        addLog(`Uptime updated: ${uptimeStr}`, 'info');
    } catch (error) {
        console.error('Uptime fetch error:', error);
        elements.uptime.textContent = 'Error';
        addLog('Failed to fetch uptime', 'error');
    }
}

// 프로세스 목록 갱신
async function updateProcesses() {
    try {
        const response = await fetch(API.processes);
        const data = await response.json();
        allProcesses = data.processes;

        elements.processCount.textContent = allProcesses.length;
        renderProcesses(allProcesses);

        addLog(`Fetched ${allProcesses.length} processes`, 'info');
    } catch (error) {
        console.error('Processes fetch error:', error);
        elements.processes.innerHTML = '<p style="color: #dc2626;">Failed to fetch processes</p>';
        addLog('Failed to fetch processes', 'error');
    }
}

// 프로세스 렌더링
function renderProcesses(processes) {
    if (processes.length === 0) {
        elements.processes.innerHTML = '<p>No processes found</p>';
        return;
    }

    const html = processes.map(p => `
        <div class="process-item">
            <div>
                <div class="process-name">${escapeHtml(p.name)}</div>
                <div class="process-pid">PID: ${p.pid}</div>
                <div style="color: #64748b; font-size: 0.85rem;">${escapeHtml(p.path)}</div>
            </div>
        </div>
    `).join('');

    elements.processes.innerHTML = html;
}

// 프로세스 필터링
function filterProcesses() {
    const query = elements.search.value.toLowerCase();
    const filtered = allProcesses.filter(p =>
        p.name.toLowerCase().includes(query) ||
        p.pid.toString().includes(query) ||
        p.path.toLowerCase().includes(query)
    );
    renderProcesses(filtered);
}

// 로그 추가
function addLog(message, type = 'info') {
    const timestamp = new Date().toLocaleTimeString();
    const entry = document.createElement('div');
    entry.className = `log-entry ${type}`;
    entry.textContent = `[${timestamp}] ${message}`;

    elements.logs.insertBefore(entry, elements.logs.firstChild);

    // 최대 100개 로그만 유지
    while (elements.logs.children.length > 100) {
        elements.logs.removeChild(elements.logs.lastChild);
    }
}

// HTML 이스케이프
function escapeHtml(text) {
    const map = {
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#039;'
    };
    return text.replace(/[&<>"']/g, m => map[m]);
}

// 시스템 종료 확인
function confirmShutdown() {
    if (confirm('⚠️  Really shutdown the system?')) {
        shutdownSystem();
    }
}

// 시스템 재부팅 확인
function confirmReboot() {
    if (confirm('⚠️  Really reboot the system?')) {
        rebootSystem();
    }
}

// 시스템 종료
async function shutdownSystem() {
    try {
        addLog('Sending shutdown command...', 'warning');
        const response = await fetch(API.shutdown, { method: 'POST' });
        const message = await response.text();
        addLog(`Shutdown: ${message}`, 'warning');
    } catch (error) {
        console.error('Shutdown error:', error);
        addLog('Shutdown command failed', 'error');
    }
}

// 시스템 재부팅
async function rebootSystem() {
    try {
        addLog('Sending reboot command...', 'warning');
        const response = await fetch(API.reboot, { method: 'POST' });
        const message = await response.text();
        addLog(`Reboot: ${message}`, 'warning');
    } catch (error) {
        console.error('Reboot error:', error);
        addLog('Reboot command failed', 'error');
    }
}

// WebSocket 연결
function connectWebSocket() {
    try {
        ws = new WebSocket(API.ws);

        ws.onopen = () => {
            addLog('✅ WebSocket connected', 'info');
        };

        ws.onmessage = (event) => {
            const message = event.data;
            addLog(`📨 ${message}`, 'info');
        };

        ws.onerror = (error) => {
            console.error('WebSocket error:', error);
            addLog('WebSocket connection error', 'error');
        };

        ws.onclose = () => {
            addLog('WebSocket disconnected, reconnecting in 3s...', 'warning');
            setTimeout(connectWebSocket, 3000);
        };
    } catch (error) {
        console.error('WebSocket connection failed:', error);
        addLog('Failed to connect WebSocket', 'error');
    }
}
