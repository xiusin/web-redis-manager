<template>
    <Tabs v-model="tab" :animated="false" style="height: 100%; width: calc(100% - 205px)">
        <TabPane label="Info" name="first" style="height: 100%; overflow-y: auto;">
            <div class='serverInfo'>
                <Row :gutter="3">
                    <Col span="4">
                    <div>
                        <Card :bordered="false">
                            <p slot="title">Version</p>
                            <p>{{ info.version }}</p>
                        </Card>
                    </div>
                    </Col>
                    <Col span="4">
                    <div>
                        <Card :bordered="false">
                            <p slot="title">Memory</p>
                            <p>{{ info.memory }}</p>
                        </Card>
                    </div>
                    </Col>
                    <Col span="4">
                    <div>
                        <Card :bordered="false">
                            <p slot="title">Client</p>
                            <p>{{ info.clientNum }}</p>
                        </Card>
                    </div>
                    </Col>
                    <Col span="4">
                    <div>
                        <Card :bordered="false">
                            <p slot="title">KEY</p>
                            <p>{{ info.keyNum }}</p>
                        </Card>
                    </div>
                    </Col>
                    <Col span="4">
                    <div>
                        <Card :bordered="false">
                            <p slot="title">Cpu Rate</p>
                            <p>{{ info.cpuRate }}</p>
                        </Card>
                    </div>
                    </Col>
                    <Col span="4">
                    <div>
                        <Card :bordered="false">
                            <p slot="title">Hit Ratio</p>
                            <p>{{ info.ratio }}</p>
                        </Card>
                    </div>
                    </Col>
                </Row>
            </div>
            <server-info :serverInfo="serverInfo" />
        </TabPane>
        <TabPane label="Config" name="second" style="height: 100%">
            <Table size="small" :columns="serverConfigColumns" :data="serverConfig" :stripe="true" :border="true"
                style="height: 100%"></Table>
        </TabPane>
        <TabPane label="SlowLog" name="three" style="height: 100%">
            <slow-log :slow-logs="slowLogs" />
        </TabPane>
        <TabPane label="Clients" name="four" style="height: 100%; overflow-y: auto;">
            <div style="clear: both;">
                <Table size="small" :columns="clientColumns" :data="clientData" :stripe="true" :border="true"
                    style="height: 100%">
                </Table>
                <div style="margin: 10px;overflow: hidden" v-if="this.clientFullData.length > clientPager.size">
                    <div style="float: right;">
                        <Page :total="clientPager.total" size="small" :current.sync="clientPager.current"
                            :page-size="clientPager.size" @on-change="clientChangePage">
                        </Page>
                    </div>
                </div>
            </div>
        </TabPane>
        <TabPane label="Charts" name="five" style="height: 100%; overflow-y: auto;">
            <Row :gutter="1" class="chartBox">
                <Col span="12">
                <div style="width: 100%; height: 300px">
                    <h3>CPU</h3>
                    <v-chart class="chart" :option="cpuOption" />
                </div>
                </Col>
                <Col span="12">
                <div style="width: 100%; height: 300px">
                    <h3>Key数</h3>
                    <v-chart class="chart" :option="keyOption" />
                </div>
                </Col>
                <Col span="12">
                <div style="width: 100%; height: 300px">
                    <h3>内存使用</h3>
                    <v-chart class="chart" :option="memOption" />
                </div>
                </Col>
                <Col span="12">
                <div style="width: 100%; height: 300px">
                    <h3>连接数</h3>
                    <v-chart class="chart" :option="connOption" />
                </div>
                </Col>
            </Row>
        </TabPane>
    </Tabs>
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
                xAxis: {
                    type: 'category',
                    boundaryGap: false,
                    data: this.connData
                },
                yAxis: {
                    type: 'value'
                },
                series: [
                    {
                        data: [],
                        type: 'line',
                        smooth: true
                    }
                ]
            },
            keyOption: {
                xAxis: {
                    type: 'category',
                    boundaryGap: false,
                    data: this.timeLineData
                },
                yAxis: {
                    type: 'value'
                },
                series: [
                    {
                        data: this.keyNumData,
                        type: 'line',
                        smooth: true
                    }
                ]
            },
            cpuOption: {
                xAxis: {
                    type: 'category',
                    boundaryGap: false,
                    data: this.timeLineData
                },
                yAxis: {
                    type: 'value'
                },
                series: [
                    {
                        data: [],
                        type: 'line',
                        smooth: true
                    }
                ]
            },
            memOption: {
                tooltip: {
                    trigger: 'axis'
                },
                xAxis: {
                    type: 'category',
                    boundaryGap: false,
                    data: this.timeLineData
                },
                yAxis: {
                    type: 'value'
                },
                series: [
                    {
                        name: '峰值',
                        type: 'line',
                        data: this.memData1
                    },
                    {
                        name: '当前',
                        type: 'line',
                        data: this.memData2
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
                    title: 'IP',
                    key: 'addr',
                    sortable: true,
                    width: 170
                },
                {
                    title: 'NAME',
                    sortable: true,
                    key: 'name'
                },
                {
                    title: 'DB INDEX',
                    sortable: true,
                    key: 'db'
                },
                {
                    title: 'COMMAND',
                    key: 'cmd'
                },
                {
                    title: 'Active Time(s)',
                    sortable: true,
                    key: 'age'
                },
                {
                    title: 'Idle Time(s)',
                    sortable: true,
                    key: 'idle'
                },
                {
                    title: 'Flags',
                    sortable: true,
                    key: 'flags'
                },
                {
                    renderHeader: (h, params) => {
                        return h('Button', {
                            props: {
                                type: 'primary',
                                size: 'small'
                            },
                            on: {
                                click: () => {
                                    this.stopInterval = !this.stopInterval
                                }
                            }
                        }, this.stopInterval ? 'Refresh' : 'Stop')
                    },
                    key: 'action',
                    fixed: 'right',
                    width: 95,
                    render: (h, params) => {
                        let isLocal = params.row.name.indexOf('RDM-') > -1
                        return !isLocal ? h('div', {
                            style: {
                                textAlign: 'center'
                            }
                        }, [
                            h('Button', {
                                props: {
                                    type: 'primary',
                                    size: 'small'
                                },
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
                            }, '关闭')
                        ]) : ''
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

<style>
.serverInfo .ivu-card-head {
    text-align: center;
}

.serverInfo .ivu-card-body {
    text-align: center;
}

.chartBox {
    text-align: center;
}

.chartBox>div {
    border: 1px solid #ccc;
    margin: 10px 2.5%;
    width: 45%;
}

.chartBox h3 {
    height: 30px;
    line-height: 30px;
    text-align: center;
    border-bottom: 1px solid #ccc;
}
</style>
