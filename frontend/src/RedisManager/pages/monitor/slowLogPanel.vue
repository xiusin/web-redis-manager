<template>
    <div class="rdm-slowlog">
        <div class="rdm-slowlog__stats">
            <div class="cell">
                <span class="label">记录数</span>
                <span class="value">{{ logs.length }}</span>
            </div>
            <div class="cell">
                <span class="label">最慢</span>
                <span class="value">{{ slowest }}</span>
            </div>
            <div class="cell">
                <span class="label">平均</span>
                <span class="value">{{ average }}</span>
            </div>
            <div class="cell">
                <span class="label">阈值</span>
                <span class="value">{{ threshold }}</span>
            </div>
            <span class="spacer"></span>
            <Input :value="keyword" size="small" placeholder="按命令过滤" clearable style="width: 200px"
                @input="(val) => $emit('update:keyword', val)" />
        </div>

        <div class="rdm-slowlog__body">
            <ChartCard class="is-chart" title="耗时分布" icon="md-stats" size="normal" height="230"
                :ready="logs.length > 0" empty-text="暂无慢查询" :option="chartOption" />
            <div class="rdm-slowlog__table">
                <Table size="small" :columns="columns" :data="filtered" stripe height="230"
                    no-data-text="暂无慢查询记录"></Table>
            </div>
        </div>
    </div>
</template>

<script>
import ChartCard from './ChartCard'
import { barOption, PALETTE } from './chartOption'

export default {
    name: 'SlowLogPanel',
    components: { ChartCard },
    props: {
        logs: { type: Array, default: () => [] },
        // SLOWLOG GET 返回的条目里带命令参数, 阈值由服务端配置决定, 前端只展示
        threshold: { type: String, default: '-' },
        keyword: { type: String, default: '' }
    },
    data() {
        return {
            columns: [
                // 19 位时间戳在 small 表格里 150px 放不下, 会折成两行
                { title: '执行时间', key: 'time', width: 178, className: 'rdm-slowlog-time' },
                { title: '耗时(ms)', key: 'used_time_ms', width: 100, sortable: true, align: 'right', className: 'rdm-slowlog-duration' },
                { title: '命令', key: 'command', ellipsis: true, className: 'rdm-slowlog-command' }
            ]
        }
    },
    computed: {
        filtered() {
            const word = String(this.keyword || '').trim().toLowerCase()
            if (!word) return this.logs
            return this.logs.filter((item) => String(item.command || '').toLowerCase().indexOf(word) > -1)
        },
        charts() {
            // 取最慢的 8 条, 用横条对比耗时, 一眼能看出谁在拖后腿
            const top = this.logs.slice().sort((a, b) => b.used_time_ms - a.used_time_ms).slice(0, 8)
            return {
                labels: top.map((item) => String(item.command || '').split(' ')[0].slice(0, 12)),
                values: top.map((item) => item.used_time_ms)
            }
        },
        chartOption() {
            return barOption(this.charts.labels, this.charts.values, PALETTE.warning)
        },
        slowest() {
            if (!this.logs.length) return '-'
            const max = Math.max.apply(null, this.logs.map((item) => item.used_time_ms))
            return max.toFixed(1) + ' ms'
        },
        average() {
            if (!this.logs.length) return '-'
            const sum = this.logs.reduce((acc, item) => acc + item.used_time_ms, 0)
            return (sum / this.logs.length).toFixed(1) + ' ms'
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';

.rdm-slowlog {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    gap: 10px;

    &__stats {
        display: flex;
        align-items: center;
        gap: 18px;
        padding: 8px 12px;
        border: 1px solid @line;
        border-radius: @radius;
        background: @surface;
        box-shadow: @shadow-xs;

        .cell {
            display: flex;
            flex-direction: column;
            gap: 1px;

            .label {
                color: @ink-300;
                font-size: 10px;
                letter-spacing: 0.04em;
                text-transform: uppercase;
            }

            .value {
                color: @ink-800;
                font-family: @font-mono;
                font-size: 13px;
                font-weight: 600;
            }
        }

        .spacer {
            flex: 1;
        }
    }

    &__body {
        display: grid;
        grid-template-columns: minmax(0, 1fr) minmax(0, 1.15fr);
        gap: 10px;
        flex: 1;
        min-height: 0;

        @media (max-width: 1180px) {
            grid-template-columns: minmax(0, 1fr);
        }
    }

    &__table {
        border: 1px solid @line;
        border-radius: @radius;
        background: @surface;
        overflow: hidden;
        min-height: 0;

        // 时间/耗时/命令用等宽字体, 数字列右对齐, 比默认表格更像运维面板
        .rdm-slowlog-time .ivu-table-cell {
            white-space: nowrap;
            color: @ink-500;
            font-family: @font-mono;
            font-size: 12px;
        }

        .rdm-slowlog-duration .ivu-table-cell {
            color: @ink-800;
            font-family: @font-mono;
            font-weight: 600;
            font-variant-numeric: tabular-nums;
        }

        .rdm-slowlog-command .ivu-table-cell {
            color: @ink-700;
            font-family: @font-mono;
            font-size: 12px;
        }
    }
}
</style>
