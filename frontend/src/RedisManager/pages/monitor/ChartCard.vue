<template>
    <div class="rdm-chart-card">
        <div class="rdm-chart-card__head">
            <span class="title"><Icon v-if="icon" :type="icon" /> {{ title }}</span>
            <span class="rdm-chart-card__spacer"></span>
            <slot name="meta">
                <span class="unit" v-if="unit">{{ unit }}</span>
            </slot>
        </div>
        <div class="rdm-chart-card__body" :style="{ height: height + 'px' }">
            <v-chart v-if="ready" class="chart" :option="option" autoresize />
            <div v-else class="rdm-chart-card__empty">
                <Icon type="md-analytics" />
                {{ emptyText }}
            </div>
        </div>
    </div>
</template>

<script>
import VChart from 'vue-echarts'

export default {
    name: 'ChartCard',
    components: { VChart },
    props: {
        title: { type: String, required: true },
        icon: { type: String, default: '' },
        unit: { type: String, default: '' },
        // 数据还没到齐时显示占位, 避免 echarts 画出一张空坐标系
        ready: { type: Boolean, default: true },
        emptyText: { type: String, default: '暂无数据' },
        option: { type: Object, required: true },
        height: { type: Number, default: 200 }
    }
}
</script>

<style lang="less">
@import '../../theme.less';

.rdm-chart-card {
    display: flex;
    flex-direction: column;
    min-width: 0;
    border: 1px solid @line;
    border-radius: @radius;
    background: @surface;
    box-shadow: @shadow-xs;
    overflow: hidden;
    transition: box-shadow 0.16s ease;

    &:hover {
        box-shadow: @shadow-sm;
    }

    &__head {
        display: flex;
        align-items: center;
        gap: 6px;
        padding: 9px 12px;
        border-bottom: 1px solid @ink-75;
        background: @surface;

        .title {
            display: flex;
            align-items: center;
            gap: 6px;
            color: @ink-700;
            font-size: 12px;
            font-weight: 600;

            .ivu-icon {
                color: @ink-300;
                font-size: 13px;
            }
        }

        .unit {
            color: @ink-300;
            font-family: @font-mono;
            font-size: 10px;
            letter-spacing: 0.02em;
        }
    }

    &__spacer {
        flex: 1;
    }

    &__body {
        position: relative;
        min-height: 0;
        padding: 4px 6px 6px;

        .chart {
            width: 100%;
            height: 100%;
        }
    }

    &__empty {
        position: absolute;
        inset: 0;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 6px;
        color: @ink-300;
        font-size: 11px;

        .ivu-icon {
            font-size: 20px;
            color: @ink-200;
        }
    }
}
</style>
