<style lang="less" rel="stylesheet/less">
    @import '../../theme.less';

    .rdm-info {
        display: flex;
        flex-direction: column;
        height: 100%;
        min-height: 0;

        .ivu-tabs {
            display: flex;
            flex-direction: column;
            flex: 1;
            min-height: 0;
        }

        .ivu-tabs-bar {
            margin-bottom: 12px;
            border-bottom: 1px solid @ink-100;
        }

        .ivu-tabs-nav-container {
            height: 36px;
        }

        .ivu-tabs-tab {
            height: 36px;
            padding: 0 12px;
            color: @ink-400;
            font-size: 12px;
            font-weight: 500;
        }

        .ivu-tabs-tab-active,
        .ivu-tabs-tab-active:hover {
            color: @brand;
            font-weight: 600;
        }

        .ivu-tabs-ink-bar {
            height: 2px;
            background: @brand;
        }

        .ivu-tabs-content {
            flex: 1;
            min-height: 0;
        }

        .ivu-tabs-tabpane {
            height: 100%;
            min-height: 0;
            display: flex;
            flex-direction: column;
        }
    }

    .rdm-metrics {
        display: grid;
        // 6 个指标在宽屏一行、窄屏两行; 用 6 列等分保证不出现半行留白
        grid-template-columns: repeat(6, minmax(0, 1fr));
        gap: 10px;
        margin-bottom: 12px;

        @media (max-width: 1280px) {
            grid-template-columns: repeat(3, minmax(0, 1fr));
        }

        @media (max-width: 720px) {
            grid-template-columns: repeat(2, minmax(0, 1fr));
        }

        .metric {
            padding: 12px 14px;
            border: 1px solid @ink-100;
            border-radius: @radius;
            background: @surface;
            box-shadow: @shadow-xs;
            transition: box-shadow 0.15s ease, transform 0.15s ease;

            &:hover {
                box-shadow: @shadow-sm;
                transform: translateY(-1px);
            }

            .metric-label {
                display: flex;
                align-items: center;
                gap: 5px;
                margin-bottom: 8px;
                color: @ink-400;
                font-size: 11px;
                font-weight: 600;
                letter-spacing: 0.06em;
                text-transform: uppercase;

                .ivu-icon {
                    font-size: 13px;
                    color: @ink-300;
                }
            }

            .metric-value {
                color: @ink-900;
                font-family: @font-mono;
                font-size: 19px;
                font-weight: 600;
                letter-spacing: -0.02em;
                overflow: hidden;
                text-overflow: ellipsis;
                white-space: nowrap;
                min-height: 24px;

                // 数据未就绪时不要显示成"坏了", 用占位骨架代替
                &.is-pending {
                    color: @ink-200;
                    font-weight: 500;
                }
            }
        }
    }

    .rdm-info-panel {
        display: flex;

        .ivu-table th .ivu-table-cell {
            white-space: nowrap;
        }

        flex-direction: column;
        border: 1px solid @ink-100;
        border-radius: @radius;
        background: @surface;
        box-shadow: @shadow-xs;
        overflow: hidden;

        .ivu-table-wrapper {
            flex: 1;
            min-height: 0;
            border: none;
            display: flex;
            flex-direction: column;
        }

        .ivu-table {
            flex: 1;
            min-height: 0;
            display: flex;
            flex-direction: column;
        }

        .ivu-table-body {
            flex: 1;
            min-height: 0;
            overflow: auto;
        }
    }

    .rdm-charts {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(360px, 1fr));
        gap: 12px;

        .chart-card {
            border: 1px solid @ink-100;
            border-radius: @radius;
            background: @surface;
            box-shadow: @shadow-xs;
            overflow: hidden;
        }

        .chart-title {
            display: flex;
            align-items: center;
            justify-content: space-between;
            padding: 10px 14px;
            border-bottom: 1px solid @ink-100;
            color: @ink-600;
            font-size: 12px;
            font-weight: 600;

            .unit {
                color: @ink-300;
                font-family: @font-mono;
                font-size: 11px;
                font-weight: 400;
            }
        }

        .chart {
            height: 260px;
        }
    }

    .serverInfo {
        .ivu-collapse {
            border: 1px solid @ink-100;
            border-radius: @radius;
            background: @surface;
            overflow: hidden;
            box-shadow: @shadow-xs;
        }

        .ivu-collapse-header {
            color: @ink-600;
            font-size: 12px;
            font-weight: 600;
        }

        .ivu-collapse-content {
            background: @surface;
        }

        pre {
            margin: 0;
            color: @ink-500;
            font-family: @font-mono;
            font-size: 12px;
            line-height: 1.8;
            user-select: text;
        }
    }

    .rdm-toolbar-inline {
        display: flex;
        align-items: center;
        gap: 8px;
        margin-bottom: 10px;

        .spacer {
            flex: 1;
        }

        .hint {
            color: @ink-300;
            font-size: 11px;
        }
    }
</style>
<template>
    <div class="rdm-info">
        <Tabs v-model="tab" :animated="false">
            <TabPane label="概览" name="first">
                <div style="flex:1;min-height:0;overflow-y:auto;">
                    <div class="rdm-metrics">
                        <div class="metric">
                            <div class="metric-label"><Icon type="md-pricetag" /> Version</div>
                            <div class="metric-value" :class="{ 'is-pending': !info.version }">{{ info.version || '—' }}</div>
                        </div>
                        <div class="metric">
                            <div class="metric-label"><Icon type="md-cube" /> Memory</div>
                            <div class="metric-value" :class="{ 'is-pending': !info.memory }">{{ info.memory || '—' }}</div>
                        </div>
                        <div class="metric">
                            <div class="metric-label"><Icon type="md-people" /> Clients</div>
                            <div class="metric-value" :class="{ 'is-pending': !info.clientNum }">{{ info.clientNum || '—' }}</div>
                        </div>
                        <div class="metric">
                            <div class="metric-label"><Icon type="md-key" /> Keys</div>
                            <div class="metric-value" :class="{ 'is-pending': !info.keyNum }">{{ info.keyNum || '—' }}</div>
                        </div>
                        <div class="metric">
                            <div class="metric-label"><Icon type="md-speedometer" /> CPU Rate</div>
                            <div class="metric-value" :class="{ 'is-pending': !info.cpuRate }">{{ info.cpuRate || '—' }}</div>
                        </div>
                        <div class="metric">
                            <div class="metric-label"><Icon type="md-trending-up" /> Hit Ratio</div>
                            <div class="metric-value" :class="{ 'is-pending': !info.ratio }">{{ info.ratio || '—' }}</div>
                        </div>
                    </div>
                    <server-info :serverInfo="serverInfo" />
                </div>
            </TabPane>

            <TabPane label="配置" name="second">
                <div class="rdm-info-panel" style="flex:1;min-height:0;">
                    <Table size="small" :columns="serverConfigColumns" :data="serverConfig" stripe></Table>
                </div>
            </TabPane>

            <TabPane label="慢查询" name="three">
                <div class="rdm-info-panel" style="flex:1;min-height:0;">
                    <slow-log :slow-logs="slowLogs" />
                </div>
            </TabPane>

            <TabPane label="客户端" name="four">
                <div class="rdm-toolbar-inline">
                    <span class="hint">每 2 秒自动刷新客户端列表</span>
                    <span class="spacer"></span>
                    <Button size="small" :type="stopInterval ? 'primary' : 'default'"
                        :icon="stopInterval ? 'md-refresh' : 'md-pause'" @click="stopInterval = !stopInterval">
                        {{ stopInterval ? '恢复刷新' : '暂停刷新' }}
                    </Button>
                </div>
                <div class="rdm-info-panel" style="flex:1;min-height:0;display:flex;flex-direction:column;">
                    <Table size="small" :columns="clientColumns" :data="clientData" stripe></Table>
                </div>
                <div style="display:flex;justify-content:flex-end;padding:10px 0 0"
                    v-if="clientFullData.length > clientPager.size">
                    <Page :total="clientPager.total" size="small" :current.sync="clientPager.current"
                        :page-size="clientPager.size" @on-change="clientChangePage" show-total>
                    </Page>
                </div>
            </TabPane>

            <TabPane label="性能图表" name="five">
                <div style="flex:1;min-height:0;overflow-y:auto;">
                    <div class="rdm-charts">
                        <div class="chart-card">
                            <div class="chart-title">CPU 使用<span class="unit">%</span></div>
                            <v-chart class="chart" :option="cpuOption" autoresize />
                        </div>
                        <div class="chart-card">
                            <div class="chart-title">Key 数量<span class="unit">个</span></div>
                            <v-chart class="chart" :option="keyOption" autoresize />
                        </div>
                        <div class="chart-card">
                            <div class="chart-title">内存占用<span class="unit">MB</span></div>
                            <v-chart class="chart" :option="memOption" autoresize />
                        </div>
                        <div class="chart-card">
                            <div class="chart-title">连接数<span class="unit">个</span></div>
                            <v-chart class="chart" :option="connOption" autoresize />
                        </div>
                    </div>
                </div>
            </TabPane>
        </Tabs>
    </div>
</template>
<script>

import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { PieChart, LineChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TitleComponent, TooltipComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import ServerInfo from './serverInfo'
import SlowLog from './slowLog'
import Api from '../../api'

use([
    CanvasRenderer,
    LineChart,
    GridComponent,
    PieChart,
    TitleComponent,
    TooltipComponent,
    LegendComponent
])

export default {
    name: 'infoTabs',
    props: {
        currentConnectionId: {
            type: Number,
            default: () => -1
        },
        currentConnectionIndex: {
            type: Number,
            default: () => 0
        }
    },
    components: {
        VChart,
        ServerInfo,
        SlowLog
    },
    data() {
        return {
            // 所有图表共用的坐标轴/网格样式, 避免四条曲线各写一套
            axisBase: {
                axisLine: { lineStyle: { color: '#eaecf0' } },
                axisTick: { show: false },
                axisLabel: { color: '#98a2b3', fontSize: 10, hideOverlap: true },
                splitLine: { lineStyle: { color: '#f2f4f7' } }
            },
            infoCollapse: 'Server',
            clientTimer: null,
            infoTimer: null,
            serverInfoTimer: null,
            lastLoadAt: 0,
            stopInterval: false,
            tab: 'first',
            info: { version: '-', memory: '-', keyNum: 0, clientNum: 0, cpuSys: 0, cpuRate: '-', process: 0, ratio: 0, prevInfo: null },
            infos: new Map(),
            timeLineData: [],
            cpuData: [],
            memData1: [],
            memData2: [],
            connData: [],
            keyNumData: [],
            connOption: {
                grid: { left: 56, right: 18, top: 18, bottom: 28, containLabel: true },
                xAxis: Object.assign({ type: 'category', boundaryGap: false, data: this.connData }, this.axisBase),
                yAxis: Object.assign({ type: 'value' }, this.axisBase),
                series: [
                    {
                        data: [],
                        type: 'line',
                        smooth: true,
                        symbol: 'none',
                        lineStyle: { width: 2, color: '#2f6bff' },
                        areaStyle: { color: 'rgba(47,107,255,0.10)' }
                    }
                ]
            },
            keyOption: {
                grid: { left: 56, right: 18, top: 18, bottom: 28, containLabel: true },
                xAxis: Object.assign({ type: 'category', boundaryGap: false, data: this.timeLineData }, this.axisBase),
                yAxis: Object.assign({ type: 'value' }, this.axisBase),
                series: [
                    {
                        data: this.keyNumData,
                        type: 'line',
                        smooth: true
                    }
                ]
            },
            cpuOption: {
                grid: { left: 56, right: 18, top: 18, bottom: 28, containLabel: true },
                xAxis: Object.assign({ type: 'category', boundaryGap: false, data: this.timeLineData }, this.axisBase),
                yAxis: Object.assign({ type: 'value' }, this.axisBase),
                series: [
                    {
                        data: [],
                        type: 'line',
                        smooth: true,
                        symbol: 'none',
                        lineStyle: { width: 2, color: '#2f6bff' },
                        areaStyle: { color: 'rgba(47,107,255,0.10)' }
                    }
                ]
            },
            memOption: {
                tooltip: {
                    trigger: 'axis'
                },
                grid: { left: 56, right: 18, top: 18, bottom: 28, containLabel: true },
                xAxis: Object.assign({ type: 'category', boundaryGap: false, data: this.timeLineData }, this.axisBase),
                yAxis: Object.assign({ type: 'value' }, this.axisBase),
                series: [
                    {
                        name: '峰值',
                        type: 'line',
                        data: this.memData1,
                        symbol: 'none',
                        lineStyle: { width: 2, color: '#98a2b3' }
                    },
                    {
                        name: '当前',
                        type: 'line',
                        data: this.memData2,
                        symbol: 'none',
                        lineStyle: { width: 2, color: '#2f6bff' },
                        areaStyle: { color: 'rgba(47,107,255,0.10)' }
                    }
                ]
            },
            slowLogs: [],
            serverConfig: [],
            serverConfigColumns: [
                {
                    title: 'KEY',
                    key: 'key',
                    width: 250
                },
                {
                    title: 'VALUE',
                    key: 'value'
                }
            ],
            clientColumns: [
                {
                    title: 'IP:PORT',
                    key: 'addr',
                    sortable: true,
                    width: 160
                },
                {
                    title: '名称',
                    key: 'name',
                    sortable: true,
                    minWidth: 120
                },
                {
                    title: 'DB',
                    sortable: true,
                    key: 'db',
                    width: 70
                },
                {
                    title: '命令',
                    key: 'cmd',
                    width: 100
                },
                {
                    title: '存活(s)',
                    sortable: true,
                    key: 'age',
                    width: 100
                },
                {
                    title: '空闲(s)',
                    sortable: true,
                    key: 'idle',
                    width: 100
                },
                {
                    title: '标记',
                    sortable: true,
                    key: 'flags',
                    width: 80
                },
                {
                    title: '操作',
                    key: 'action',
                    fixed: 'right',
                    width: 90,
                    align: 'center',
                    render: (h, params) => {
                        const isLocal = (params.row.name || '').indexOf('RDM-') > -1
                        if (isLocal) return h('span', { style: { color: '#98a2b3' } }, '-')
                        return h('Button', {
                            props: { type: 'error', size: 'small', ghost: true },
                            on: {
                                click: () => {
                                    Api.sendCommand({
                                        command: '["CLIENT", "KILL", "' + params.row.addr + '"]',
                                        id: this.currentConnectionId
                                    }, (data) => {
                                        if (data.status === 200 && data.data === 'OK') {
                                            this.$Message.success('关闭客户端连接成功')
                                        } else {
                                            this.$Message.error('关闭客户端失败' + data.msg)
                                        }
                                    })
                                }
                            }
                        }, 'Kill')
                    }
                }
            ],
            clientFullData: [],
            clientData: [],
            clientPager: {
                current: 1,
                total: 1,
                size: 15
            },
            serverInfo: {}
        }
    },
    mounted() {
        this.loadInfo()
    },
    beforeDestroy() {
        this.clearTimers()
    },
    methods: {
        clearTimers() {
            clearInterval(this.clientTimer)
            clearInterval(this.infoTimer)
            clearInterval(this.serverInfoTimer)
            this.clientTimer = null
            this.infoTimer = null
            this.serverInfoTimer = null
        },
        clientChangePage() {
            this.clientData = this.clientFullData.slice((this.clientPager.current - 1) * this.clientPager.size, this.clientPager.current * this.clientPager.size)
        },
        // 安全地取正则第一个捕获组, 字段缺失时返回 null 而不是抛异常
        matchValue(source, reg) {
            if (!source) return null
            const matched = String(source).match(reg)
            return matched ? matched[1] : null
        },
        loadInfo() {
            if (this.currentConnectionId < 0) {
                this.$Message.error('请确定连接是否正常')
                return
            }
            // 防止重复请求把服务打爆: 同一连接 1s 内只发一次
            const now = Date.now()
            if (this.lastLoadAt && now - this.lastLoadAt < 1000) return
            this.lastLoadAt = now

            Api.info({
                id: this.currentConnectionId
            }, (data) => {
                if (data.status === 200) {
                    let dataStrs = data.data.data.split('\r\n')
                    let infos = {}
                    let objVal = []
                    let objKey = ''
                    this.infoCollapse = ''
                    for (let i = 0; i < dataStrs.length; i++) {
                        if (dataStrs[i].indexOf('# ') > -1) {
                            if (objVal.length > 0 && objKey !== '') {
                                infos[objKey] = objVal.join('\r\n')
                            }
                            objKey = dataStrs[i].replace('#', '').replace(' ', '')
                            if (this.infoCollapse === '') {
                                this.infoCollapse = objKey
                            }
                            objVal = []
                        } else {
                            objVal.push(dataStrs[i])
                        }
                    }
                    infos[objKey] = objVal.join('\r\n')
                    this.serverInfo = Object.assign({}, infos)
                    this.infoCard(infos)
                    let config = []
                    let srvConfig = data.data.config
                    for (let i = 0; i < srvConfig.length; i = i + 2) {
                        if (srvConfig[i] !== 'requirepass') {
                            config.push({ 'key': srvConfig[i], 'value': srvConfig[i + 1] })
                        }
                    }
                    this.serverConfig = config

                    for (let i = 0; i < data.data.slowLogs.length; i++) {
                        data.data.slowLogs[i].used_time_s = (data.data.slowLogs[i].used_time / 1000 / 1000).toFixed(3)
                    }

                    this.slowLogs = data.data.slowLogs
                } else {
                    this.$Message.error(data.msg)
                }
            })
        },
        loopEvent() { // 获取客户端信息
            if (this.stopInterval) return
            Api.sendCommand({
                command: '["CLIENT", "LIST"]',
                id: this.currentConnectionId
            }, (data) => {
                let clientData = []
                data.data.split('\n').forEach((value) => {
                    if (value) {
                        let vd = {}
                        value.split(' ').forEach((vv) => {
                            let ss = vv.split('=')
                            if (['db', 'age', 'idle'].includes(ss[0])) {
                                ss[1] = parseInt(ss[1])
                            }
                            vd[ss[0]] = ss[1]
                        })
                        clientData.push(vd)
                    }
                })
                this.clientFullData = clientData
                this.clientPager.total = clientData.length
                this.clientChangePage()
            })
        },
        infoCard() {
            const prev = this.info
            try {
                this.parseInfoCard(prev)
            } catch (e) {
                // 部分 Redis 版本/中间件返回的 info 字段不全, 解析失败不影响其它面板
                console.warn('parse info failed', e)
            }
            this.info.prevInfo = prev
        },
        parseInfoCard() {
            const serverInfo = this.serverInfo
            this.info.version = this.matchValue(serverInfo.Server, /redis_version:(\S+)/) || '-'
            this.info.memory = this.matchValue(serverInfo.Memory, /used_memory_human:(\S+)/) || '-'
            const peakMemory = this.matchValue(serverInfo.Memory, /used_memory_peak_human:([0-9]+(?:\.?[0-9]+)?)/) || '0'
            this.info.keyNum = 0
            ;(serverInfo.Keyspace || '').split('\r\n').forEach((item) => {
                const keys = this.matchValue(item, /db\d+:keys=(\d+),/)
                if (keys) {
                    this.info.keyNum += parseInt(keys)
                }
            })
            this.info.clientNum = this.matchValue(serverInfo.Clients, /connected_clients:(\d+)/) || 0

            const cpuSys = this.matchValue(serverInfo.CPU, /used_cpu_sys:([0-9.]+)/) || '0'
            this.info.cpuSys = parseFloat(cpuSys).toFixed(3)
            if (this.info.prevInfo) {
                this.info.cpuRate = (((this.info.cpuSys - this.info.prevInfo.cpuSys) / 2) * 100).toFixed(3) + '%'
            } else {
                this.info.cpuRate = '0%'
            }

            const keyspaceHits = parseFloat(this.matchValue(serverInfo.Stats, /keyspace_hits:(\d+)/) || 0)
            const keyspaceMisses = parseFloat(this.matchValue(serverInfo.Stats, /keyspace_misses:(\d+)/) || 0)
            const totalAccess = keyspaceHits + keyspaceMisses
            this.info.ratio = totalAccess === 0 ? '0%' : (keyspaceHits * 100 / totalAccess).toFixed(2) + '%'

            const now = new Date()
            const pad = (n) => (n > 9 ? '' + n : '0' + n)
            this.timeLineData.push(pad(now.getHours()) + ':' + pad(now.getMinutes()) + ':' + pad(now.getSeconds()))
            this.cpuData.push(parseFloat(cpuSys).toFixed(2))
            this.memData1.push(peakMemory.replace('M', ''))
            this.memData2.push(String(this.info.memory).replace('M', ''))
            this.connData.push(this.info.clientNum)
            this.keyNumData.push(this.info.keyNum)
            this.timeLineData = this.timeLineData.slice(-30)
            this.cpuData = this.cpuData.slice(-30)
            this.memData1 = this.memData1.slice(-30)
            this.memData2 = this.memData2.slice(-30)
            this.connData = this.connData.slice(-30)
            this.keyNumData = this.keyNumData.slice(-30)
            this.syncChartData()
        },
        // 整体替换 option 对象, 让 echarts 走一次 diff 而不是逐字段触发响应式
        syncChartData() {
            this.cpuOption = this.buildLineOption(this.cpuOption, [{ data: this.cpuData }])
            this.connOption = this.buildLineOption(this.connOption, [{ data: this.connData }])
            this.keyOption = this.buildLineOption(this.keyOption, [{ data: this.keyNumData }])
            this.memOption = this.buildLineOption(this.memOption, [
                { data: this.memData1 },
                { data: this.memData2 }
            ])
        },
        buildLineOption(option, seriesData) {
            const series = option.series.map((item, index) => Object.assign({}, item, seriesData[index]))
            return Object.assign({}, option, {
                xAxis: Object.assign({}, option.xAxis, { data: this.timeLineData }),
                series: series
            })
        }
    },
    watch: {
        currentConnectionId() {
            this.clearTimers()
            this.loadInfo()
        },
        tab(newVal, oldVal) {
            // 切走时停掉上一个面板的轮询, 避免后台持续请求
            if (oldVal === 'four') {
                clearInterval(this.clientTimer)
                this.clientTimer = null
            }
            if (oldVal === 'five') {
                clearInterval(this.infoTimer)
                this.infoTimer = null
            }
            if (newVal === 'four' && !this.clientTimer) {
                this.loopEvent()
                this.clientTimer = setInterval(this.loopEvent, 2000)
            }
            if (newVal === 'five' && !this.infoTimer) {
                this.infoTimer = setInterval(this.loadInfo, 2000)
            }
        }
    }
}
</script>

