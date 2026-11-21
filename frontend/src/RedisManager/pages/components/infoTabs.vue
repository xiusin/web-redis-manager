<template>
    <div class="rdm-info">
        <Tabs v-model="tab" :animated="false">
            <!-- 概览: 关键指标 + 实时走势 -->
            <TabPane label="概览" name="overview">
                <div class="rdm-info__scroll">
                    <div class="rdm-metrics">
                        <div class="metric" v-for="item in metrics" :key="item.label">
                            <div class="metric-label">
                                <Icon :type="item.icon" /> {{ item.label }}
                            </div>
                            <div class="metric-value" :class="{ 'is-pending': !item.value }">
                                {{ item.value || '—' }}
                            </div>
                            <div class="metric-sub">{{ item.sub || '&nbsp;' }}</div>
                        </div>
                    </div>

                    <div class="rdm-charts">
                        <div class="rdm-charts__item">
                            <ChartCard title="内存占用" icon="md-cube" unit="MB" height="180"
                                :option="memoryOption" :ready="history.labels.length > 0" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="缓存命中率" icon="md-checkmark-circle" unit="%" height="180"
                                :option="hitOption" :ready="history.labels.length > 0" />
                        </div>
                    </div>
                </div>
            </TabPane>

            <!-- 性能图表: 全部监控曲线 -->
            <TabPane label="性能图表" name="chart">
                <div class="rdm-info__scroll">
                    <div class="rdm-toolbar-inline">
                        <span class="hint">
                            采样间隔 {{ interval / 1000 }} 秒 · 保留最近 {{ maxPoints }} 个采样点
                            <template v-if="sampledAt"> · 最后更新 {{ sampledAt }}</template>
                        </span>
                        <span class="spacer"></span>
                        <Button size="small" :type="paused ? 'primary' : 'default'" :icon="paused ? 'md-play' : 'md-pause'"
                            @click="paused = !paused">{{ paused ? '恢复采样' : '暂停采样' }}</Button>
                        <Button size="small" icon="md-trash" @click="clearHistory">清空曲线</Button>
                    </div>

                    <div class="rdm-charts">
                        <div class="rdm-charts__item is-wide">
                            <ChartCard title="IO 吞吐" icon="md-swap" unit="KB/s" :option="ioOption"
                                :ready="history.labels.length > 1" height="200" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="命令速率" icon="md-flash" unit="ops/s" :option="opsOption"
                                :ready="history.labels.length > 1" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="客户端连接" icon="md-people" unit="个" :option="connOption"
                                :ready="history.labels.length > 0" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="内存占用" icon="md-cube" unit="MB" :option="memoryOption"
                                :ready="history.labels.length > 0" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="Key 数量" icon="md-key" unit="个" :option="keyOption"
                                :ready="history.labels.length > 0" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="缓存命中率" icon="md-checkmark-circle" unit="%" :option="hitOption"
                                :ready="history.labels.length > 0" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="CPU 累计占用" icon="md-speedometer" unit="s" :option="cpuOption"
                                :ready="history.labels.length > 1" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="内存碎片率" icon="md-analytics" unit="x" :option="fragOption"
                                :ready="history.labels.length > 0" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="命中 / 未命中" icon="md-checkmark-circle" unit="次/s" :option="hitRateOption"
                                :ready="history.labels.length > 1" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="过期 / 淘汰" icon="md-trash" unit="个/s" :option="expireOption"
                                :ready="history.labels.length > 1" height="190" />
                        </div>
                        <div class="rdm-charts__item">
                            <ChartCard title="新建 / 拒绝连接" icon="md-people" unit="个/s" :option="connRateOption"
                                :ready="history.labels.length > 1" height="190" />
                        </div>
                        <div class="rdm-charts__item" v-for="item in donuts" :key="item.title">
                            <ChartCard :title="item.title" :icon="item.icon" :option="item.option"
                                :ready="item.ready" height="190" />
                        </div>
                    </div>
                </div>
            </TabPane>

            <TabPane label="客户端" name="clients">
                <client-table :clients="clients" :interval="interval" :paused="paused" :updated-at="sampledAt"
                    :read-only="readOnly" @toggle="paused = !paused" @kill="killClient" />
            </TabPane>

            <TabPane label="慢查询" name="slowlog">
                <slow-log-panel :logs="slowLogs" :threshold="slowLogThreshold" :keyword.sync="slowLogKeyword" />
            </TabPane>

            <TabPane label="配置" name="config">
                <div class="rdm-info-panel">
                    <div class="rdm-config-bar">
                        <span class="title"><Icon type="md-options" /> 配置项</span>
                        <span class="count">{{ configFilter.trim() ? filteredConfigRows.length + ' / ' + configRows.length : configRows.length }}</span>
                        <span class="spacer"></span>
                        <Input v-model="configFilter" size="small" placeholder="按参数名过滤" clearable
                            style="width: 220px" />
                    </div>
                    <Table class="rdm-config-table" size="small" :columns="configColumns" :data="filteredConfigRows"
                        stripe no-data-text="没有匹配的配置项"></Table>
                </div>
            </TabPane>

            <TabPane label="INFO 原文" name="raw">
                <server-info :server-info="groups" />
            </TabPane>
        </Tabs>
    </div>
</template>

<script>
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, PieChart, BarChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TitleComponent, TooltipComponent } from 'echarts/components'
import ServerInfo from './serverInfo'
import ChartCard from '../monitor/ChartCard'
import ClientTable from '../monitor/clientTable'
import SlowLogPanel from '../monitor/slowLogPanel'
import { PALETTE, lineSeries, timeSeriesOption, donutOption } from '../monitor/chartOption'
import { splitGroups, snapshot, parseClientList, delta, formatUptime, formatBytes, formatCount } from '../monitor/info'
import Api from '../../api'

use([CanvasRenderer, LineChart, PieChart, BarChart, GridComponent, TitleComponent, TooltipComponent, LegendComponent])

const MAX_POINTS = 60

// 曲线历史全部塞进一个对象: 每轮采样只替换一次引用, echarts 只走一次 diff
const emptyHistory = () => ({ labels: [], series: {} })

const DONUT_COLORS = [PALETTE.brand, PALETTE.info, PALETTE.success, PALETTE.warning, PALETTE.violet, PALETTE.pink, PALETTE.muted]

export default {
    name: 'infoTabs',
    components: { ServerInfo, ChartCard, ClientTable, SlowLogPanel },
    props: {
        currentConnectionId: { type: Number, default: () => -1 },
        currentConnectionIndex: { type: Number, default: () => 0 },
        readOnly: { type: Boolean, default: false }
    },
    data() {
        return {
            tab: 'overview',
            interval: 2000,
            maxPoints: MAX_POINTS,
            timer: null,
            paused: false,
            loading: false,
            lastLoadAt: 0,
            sampledAt: '',
            groups: {},
            info: {},
            snap: {},
            prevSnap: null,
            prevAt: 0,
            clients: [],
            slowLogs: [],
            slowLogThreshold: '-',
            slowLogKeyword: '',
            configRows: [],
            configFilter: '',
            // 曲线历史必须在这里初始化: 模板里的 :option 会在首次渲染时求值,
            // 只靠 reset() 赋值会让 memoryOption 读到 undefined.labels
            history: emptyHistory(),
            configColumns: [
                { title: '参数', key: 'key', width: 300, className: 'rdm-config-key' },
                { title: '当前值', key: 'value', className: 'rdm-config-value' }
            ]
        }
    },
    computed: {
        alive() {
            const id = this.currentConnectionId
            return id !== undefined && id !== null && id !== '' && Number(id) >= 0
        },
        filteredConfigRows() {
            const word = this.configFilter.trim().toLowerCase()
            if (!word) return this.configRows
            return this.configRows.filter((item) => String(item.key || '').toLowerCase().indexOf(word) > -1)
        },
        metrics() {
            const info = this.info
            if (!info.version) return []
            return [
                {
                    label: '版本',
                    icon: 'md-pricetag',
                    value: info.version,
                    sub: info.mode === 'cluster' ? '集群模式' : '已运行 ' + formatUptime(info.uptime)
                },
                {
                    label: '内存',
                    icon: 'md-cube',
                    value: formatBytes(info.usedMemory),
                    sub: '峰值 ' + formatBytes(info.peakMemory)
                },
                {
                    label: 'Key 总数',
                    icon: 'md-key',
                    value: formatCount(info.totalKeys),
                    sub: (info.keyspace || []).length + ' 个 DB 有数据'
                },
                {
                    label: '连接数',
                    icon: 'md-people',
                    value: String(info.clients || 0),
                    sub: (info.blockedClients || 0) + ' 个阻塞'
                },
                {
                    label: '命中率',
                    icon: 'md-checkmark-circle',
                    value: info.hitRatio.toFixed(2) + '%',
                    sub: formatCount(info.hits) + ' 命中 / ' + formatCount(info.misses) + ' 未命中'
                },
                {
                    label: '命令速率',
                    icon: 'md-flash',
                    value: formatCount(info.ops) + '/s',
                    sub: '累计 ' + formatCount(info.totalCommands)
                },
                {
                    label: 'IO 入 / 出',
                    icon: 'md-swap',
                    value: formatBytes(info.netIn) + '/s',
                    sub: '出 ' + formatBytes(info.netOut) + '/s'
                },
                {
                    label: '淘汰 / 过期',
                    icon: 'md-trash',
                    value: formatCount(info.evictedKeys) + ' / ' + formatCount(info.expiredKeys),
                    sub: info.memFragmentation ? '内存碎片率 ' + info.memFragmentation.toFixed(2) : ''
                }
            ]
        },
        memoryOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('当前', this.series('memory'), PALETTE.brand, PALETTE.brandSoft),
                lineSeries('峰值', this.series('memoryPeak'), PALETTE.muted)
            ], { valueFormatter: (val) => val + ' MB' })
        },
        hitOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('命中率', this.series('hit'), PALETTE.success, PALETTE.successSoft)
            ], { valueFormatter: (val) => val + '%' })
        },
        connOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('连接数', this.series('clients'), PALETTE.info, PALETTE.infoSoft),
                lineSeries('阻塞', this.series('blocked'), PALETTE.danger, PALETTE.dangerSoft)
            ])
        },
        fragOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('碎片率', this.series('frag'), PALETTE.warning)
            ], { valueFormatter: (val) => Number(val).toFixed(2) + 'x' })
        },
        hitRateOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('命中', this.series('hitRate'), PALETTE.success, PALETTE.successSoft),
                lineSeries('未命中', this.series('missRate'), PALETTE.danger, PALETTE.dangerSoft)
            ], { valueFormatter: (val) => formatCount(val) + ' /s' })
        },
        expireOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('过期', this.series('expired'), PALETTE.info, PALETTE.infoSoft),
                lineSeries('淘汰', this.series('evicted'), PALETTE.warning, PALETTE.warningSoft)
            ], { valueFormatter: (val) => formatCount(val) + ' /s' })
        },
        connRateOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('新建', this.series('newConns'), PALETTE.brand, PALETTE.brandSoft),
                lineSeries('拒绝', this.series('rejected'), PALETTE.danger, PALETTE.dangerSoft)
            ], { valueFormatter: (val) => formatCount(val) + ' /s' })
        },
        keyOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('Key 数量', this.series('keys'), PALETTE.violet, 'rgba(122, 90, 248, 0.10)')
            ])
        },
        opsOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('命令 / 秒', this.series('ops'), PALETTE.warning, PALETTE.warningSoft)
            ])
        },
        ioOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('入流量', this.series('netIn'), PALETTE.brand, PALETTE.brandSoft),
                lineSeries('出流量', this.series('netOut'), PALETTE.pink, 'rgba(238, 70, 188, 0.08)')
            ], { valueFormatter: (val) => formatBytes(val * 1024) + '/s' })
        },
        cpuOption() {
            return timeSeriesOption(this.history.labels, [
                lineSeries('Sys', this.series('cpuSys'), PALETTE.brand),
                lineSeries('User', this.series('cpuUser'), PALETTE.info)
            ], { valueFormatter: (val) => val + ' s' })
        },
        donuts() {
            const info = this.info
            const peak = info.peakMemory || 0
            const used = info.usedMemory || 0
            const memoryItems = [
                { name: '已用', value: +(used / 1024 / 1024).toFixed(2), itemStyle: { color: PALETTE.brand } },
                { name: '峰值差额', value: +(Math.max(0, peak - used) / 1024 / 1024).toFixed(2), itemStyle: { color: PALETTE.hair } }
            ]
            const keyItems = (info.keyspace || []).slice(0, 8).map((item, index) => ({
                name: 'db' + item.db,
                value: item.keys,
                itemStyle: { color: DONUT_COLORS[index % DONUT_COLORS.length] }
            }))
            return [
                {
                    title: '内存用量',
                    icon: 'md-pie',
                    ready: used > 0,
                    option: donutOption(memoryItems, '已用 / MB', (used / 1024 / 1024).toFixed(1))
                },
                {
                    title: '各 DB key 分布',
                    icon: 'md-grid',
                    ready: keyItems.length > 0,
                    option: donutOption(keyItems, 'Key 总数', formatCount(info.totalKeys))
                }
            ]
        }
    },
    mounted() {
        this.start()
    },
    beforeDestroy() {
        this.stop()
    },
    watch: {
        currentConnectionId() {
            this.reset()
            this.start()
        },
        paused() {
            this.start()
        },
        tab(val) {
            // 客户端列表不进主采样回路, 进面板时单独拉一次
            if (val === 'clients') this.loadClients()
        }
    },
    methods: {
        // 历史曲线取值, 缺列时给空数组
        series(name) {
            return this.history.series[name] || []
        },
        start() {
            this.stop()
            if (!this.alive || this.paused) return
            this.load()
            this.timer = setInterval(this.load, this.interval)
        },
        stop() {
            if (this.timer) clearInterval(this.timer)
            this.timer = null
        },
        reset() {
            this.stop()
            this.history = emptyHistory()
            this.clients = []
            this.slowLogs = []
            this.groups = {}
            this.info = {}
            this.snap = {}
            this.prevSnap = null
            this.prevAt = 0
            this.sampledAt = ''
        },
        load() {
            if (!this.alive) {
                this.stop()
                return
            }
            // 切 tab / 快速切换连接时避免重复打服务
            const now = Date.now()
            if (this.loading || (this.lastLoadAt && now - this.lastLoadAt < 1000)) return
            this.loading = true
            this.lastLoadAt = now

            Api.info({ id: this.currentConnectionId }, (data) => {
                this.loading = false
                if (!data || data.status !== 200) {
                    this.$Message.error((data && data.msg) || '读取服务信息失败')
                    return
                }
                this.consume(data.data || {})
            })
        },
        consume(payload) {
            const groups = splitGroups(payload.data || '')
            const snap = snapshot(groups)
            const now = Date.now()
            const seconds = this.prevAt ? (now - this.prevAt) / 1000 : 0

            // 累计值按秒差分; 实例重启或主从切换后为负数, delta 里已归零
            snap.ops = delta(snap.totalCommands, this.prevSnap && this.prevSnap.totalCommands, seconds)
            snap.netIn = delta(snap.netInput, this.prevSnap && this.prevSnap.netInput, seconds)
            snap.netOut = delta(snap.netOutput, this.prevSnap && this.prevSnap.netOutput, seconds)
            // 累计计数器统一按秒差分, 曲线比概览里的总数更能看出突增
            snap.hitRate = delta(snap.hits, this.prevSnap && this.prevSnap.hits, seconds)
            snap.missRate = delta(snap.misses, this.prevSnap && this.prevSnap.misses, seconds)
            snap.expiredRate = delta(snap.expiredKeys, this.prevSnap && this.prevSnap.expiredKeys, seconds)
            snap.evictedRate = delta(snap.evictedKeys, this.prevSnap && this.prevSnap.evictedKeys, seconds)
            snap.newConns = delta(snap.totalConnections, this.prevSnap && this.prevSnap.totalConnections, seconds)
            snap.rejectedRate = delta(snap.rejectedConnections, this.prevSnap && this.prevSnap.rejectedConnections, seconds)

            this.groups = groups
            this.snap = snap
            this.info = snap
            this.prevSnap = snap
            this.prevAt = now
            this.slowLogs = this.normalizeSlowLogs(payload.slowLogs || [])
            this.configRows = this.normalizeConfig(payload.config || [])
            this.pushHistory(snap)
            this.sampledAt = this.clock()
        },
        pushHistory(snap) {
            const labels = this.history.labels.concat([this.clock()]).slice(-this.maxPoints)
            const series = this.history.series
            const point = {
                memory: +(snap.usedMemory / 1024 / 1024).toFixed(2),
                memoryPeak: +(snap.peakMemoryMB || 0).toFixed(2),
                hit: snap.hitRatio,
                hitRate: snap.hitRate,
                missRate: snap.missRate,
                clients: snap.clients,
                blocked: snap.blockedClients,
                keys: snap.totalKeys,
                frag: snap.memFragmentation,
                ops: snap.ops,
                netIn: +(snap.netIn / 1024).toFixed(1),
                netOut: +(snap.netOut / 1024).toFixed(1),
                expired: snap.expiredRate,
                evicted: snap.evictedRate,
                newConns: snap.newConns,
                rejected: snap.rejectedRate,
                cpuSys: snap.cpuSys,
                cpuUser: snap.cpuUser
            }
            const next = {}
            Object.keys(point).forEach((key) => {
                next[key] = (series[key] || []).concat([point[key]]).slice(-this.maxPoints)
            })
            this.history = { labels, series: next }
        },
        clearHistory() {
            this.history = emptyHistory()
            this.prevSnap = null
            this.prevAt = 0
            this.$Message.success('曲线已清空, 下一轮采样重新开始')
        },
        loadClients() {
            if (!this.alive) return
            Api.sendCommand({ command: '["CLIENT", "LIST"]', id: this.currentConnectionId }, (data) => {
                if (!data || data.status !== 200) return
                this.clients = parseClientList(data.data)
            })
        },
        killClient(addr) {
            if (this.readOnly) {
                this.$Message.warning('只读模式下不允许断开客户端连接')
                return
            }
            Api.sendCommand({
                command: '["CLIENT", "KILL", "' + addr + '"]',
                id: this.currentConnectionId
            }, (data) => {
                if (data && data.status === 200) {
                    this.$Message.success('已断开 ' + addr)
                    this.loadClients()
                } else {
                    this.$Message.error('断开失败: ' + ((data && data.msg) || '未知错误'))
                }
            })
        },
        normalizeSlowLogs(logs) {
            return logs.map((item) => Object.assign({}, item, {
                // SLOWLOG 的耗时单位是微秒, 界面统一按毫秒读
                used_time_ms: +((parseFloat(item.used_time) || 0) / 1000).toFixed(3)
            }))
        },
        normalizeConfig(pairs) {
            const rows = []
            for (let i = 0; i + 1 < pairs.length; i = i + 2) {
                // 密码类配置不在界面上显示明文
                if (/^(requirepass|masterauth|.*password.*|.*_pass)$/i.test(pairs[i])) continue
                rows.push({ key: pairs[i], value: pairs[i + 1] })
            }
            return rows
        },
        clock() {
            const date = new Date()
            const pad = (val) => (val > 9 ? '' + val : '0' + val)
            return pad(date.getHours()) + ':' + pad(date.getMinutes()) + ':' + pad(date.getSeconds())
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './infoTabs.vue.style';
</style>
