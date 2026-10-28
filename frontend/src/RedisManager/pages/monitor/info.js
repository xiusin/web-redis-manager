// INFO 文本 -> 结构化指标
// 只做纯函数解析, 不碰 DOM / 组件状态, 方便单测与复用

// INFO 原文字段(字符串)取值, 缺字段返回 null 而不是抛异常
export function field(groupText, name) {
    if (!groupText) return null
    const matched = String(groupText).match(new RegExp('(?:^|\\n)' + name + ':([^\\r\\n]*)'))
    return matched ? matched[1].trim() : null
}

export function num(groupText, name, fallback = 0) {
    const raw = field(groupText, name)
    if (raw === null || raw === '') return fallback
    const parsed = parseFloat(raw)
    return Number.isFinite(parsed) ? parsed : fallback
}

// "1.5M" / "0" / "12B" -> MB。Redis 的 *_human 字段单位会随量级变化, 统一折算
export function toMB(human, fallbackBytes) {
    const text = String(human || '').trim().toUpperCase()
    const matched = text.match(/^([0-9.]+)\s*([KMGTP]?)/)
    if (!matched) {
        return fallbackBytes ? +(fallbackBytes / 1024 / 1024).toFixed(2) : 0
    }
    const value = parseFloat(matched[1])
    if (!Number.isFinite(value)) return 0
    const factor = { '': 1, K: 1 / 1024, M: 1, G: 1024, T: 1024 * 1024, P: 1024 * 1024 * 1024 }[matched[2]]
    return +(value * (factor === undefined ? 1 : factor)).toFixed(2)
}

// INFO 按 "# Group" 切成 { Server: 'k:v\r\n...', Clients: ... }
export function splitGroups(text) {
    const groups = {}
    let key = ''
    let buffer = []
    const flush = () => {
        if (key !== '') groups[key] = buffer.join('\r\n')
    }
    String(text || '').split('\r\n').forEach((line) => {
        if (line.indexOf('# ') === 0) {
            flush()
            key = line.replace('#', '').trim()
            buffer = []
            return
        }
        if (line.trim() !== '') buffer.push(line)
    })
    flush()
    return groups
}

// 键空间: "db0:keys=12,expires=3,avg_ttl=0" -> [{ db: 0, keys, expires }]
export function parseKeyspace(groupText) {
    const dbs = []
    String(groupText || '').split(/\r?\n/).forEach((line) => {
        const matched = line.match(/^db(\d+):keys=(\d+),expires=(\d+)/)
        if (matched) {
            dbs.push({ db: parseInt(matched[1]), keys: parseInt(matched[2]), expires: parseInt(matched[3]) })
        }
    })
    return dbs
}

// 从一次 INFO 快照里抽出图表要用的所有数字
export function snapshot(groups) {
    const memory = groups.Memory
    const stats = groups.Stats
    const clients = groups.Clients
    const cpu = groups.CPU
    const persistence = groups.Persistence
    const keyspace = parseKeyspace(groups.Keyspace)
    const totalKeys = keyspace.reduce((sum, item) => sum + item.keys, 0)
    const hits = num(stats, 'keyspace_hits')
    const misses = num(stats, 'keyspace_misses')
    const accesses = hits + misses
    return {
        // 概览
        version: field(groups.Server, 'redis_version') || '-',
        mode: field(groups.Server, 'redis_mode') || 'standalone',
        uptime: num(groups.Server, 'uptime_in_seconds'),
        usedMemory: num(memory, 'used_memory'),
        usedMemoryHuman: field(memory, 'used_memory_human') || '-',
        usedMemoryMB: toMB(field(memory, 'used_memory_human'), num(memory, 'used_memory')),
        peakMemoryMB: toMB(field(memory, 'used_memory_peak_human'), num(memory, 'used_memory_peak')),
        maxMemory: num(memory, 'maxmemory'),
        maxMemoryHuman: field(memory, 'maxmemory_human') || '0B',
        memFragmentation: num(memory, 'mem_fragmentation_ratio'),
        // 客户端 / 键
        clients: num(clients, 'connected_clients'),
        blockedClients: num(clients, 'blocked_clients'),
        totalKeys,
        expires: keyspace.reduce((sum, item) => sum + item.expires, 0),
        keyspace,
        // 缓存命中
        hits,
        misses,
        hitRatio: accesses === 0 ? 0 : +((hits * 100) / accesses).toFixed(2),
        expiredKeys: num(stats, 'expired_keys'),
        evictedKeys: num(stats, 'evicted_keys'),
        // 命令 / IO(累计值, 需要按秒差分)
        totalCommands: num(stats, 'total_commands_processed'),
        totalConnections: num(stats, 'total_connections_received'),
        netInput: num(stats, 'total_net_input_bytes'),
        netOutput: num(stats, 'total_net_output_bytes'),
        rejectedConnections: num(stats, 'rejected_connections'),
        // CPU
        cpuSys: num(cpu, 'used_cpu_sys'),
        cpuUser: num(cpu, 'used_cpu_user'),
        // 持久化
        rdbLastStatus: field(persistence, 'rdb_last_bgsave_status') || '-',
        rdbLastSave: num(persistence, 'rdb_last_bgsave_time_sec', -1),
        aofEnabled: field(persistence, 'aof_enabled') === '1',
        loading: field(persistence, 'loading') === '1'
    }
}

export function formatUptime(seconds) {
    const total = Math.max(0, Math.floor(seconds || 0))
    const day = Math.floor(total / 86400)
    const hour = Math.floor((total % 86400) / 3600)
    if (day > 0) return day + 'd ' + hour + 'h'
    const minute = Math.floor((total % 3600) / 60)
    if (hour > 0) return hour + 'h ' + minute + 'm'
    return minute + 'm'
}

export function formatBytes(bytes) {
    const value = Number(bytes) || 0
    if (value < 1024) return value + ' B'
    if (value < 1024 * 1024) return (value / 1024).toFixed(1) + ' KB'
    if (value < 1024 * 1024 * 1024) return (value / 1024 / 1024).toFixed(1) + ' MB'
    return (value / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

// 千分位比用 K/M 缩写更好核对, 概览里的数字也不会长到溢出
export function formatCount(value) {
    const numVal = Number(value) || 0
    return numVal.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

// 两个累计快照之间按秒差分; 差值出现负数(实例重启/主从切换)时按 0 处理
export function delta(cur, prev, seconds) {
    if (!prev || seconds <= 0) return 0
    const diff = cur - prev
    if (!Number.isFinite(diff) || diff < 0) return 0
    return +(diff / seconds).toFixed(2)
}

// CLIENT LIST: 每行 "id=3 addr=1.2.3.4:5 name= db=0 age=12 idle=0 cmd=client|list"
export function parseClientList(text) {
    const rows = []
    String(text || '').split('\n').forEach((line) => {
        if (!line.trim()) return
        const row = {}
        line.split(' ').forEach((pair) => {
            const at = pair.indexOf('=')
            if (at < 0) return
            const key = pair.slice(0, at)
            const value = pair.slice(at + 1)
            row[key] = ['db', 'age', 'idle'].indexOf(key) > -1 ? parseInt(value) || 0 : value
        })
        if (row.addr) rows.push(row)
    })
    return rows
}
