// 统一的图表外观: 与 theme.less 里的设计令牌保持同一套颜色/字号
// 所有 option 都由纯函数生成, 组件只负责把序列塞进来

export const PALETTE = {
    brand: '#2f6bff',
    brandSoft: 'rgba(47, 107, 255, 0.12)',
    success: '#12b76a',
    successSoft: 'rgba(18, 183, 106, 0.12)',
    warning: '#f79009',
    warningSoft: 'rgba(247, 144, 9, 0.12)',
    danger: '#f04438',
    dangerSoft: 'rgba(240, 68, 56, 0.12)',
    info: '#2e90fa',
    infoSoft: 'rgba(46, 144, 250, 0.12)',
    violet: '#7a5af8',
    pink: '#ee46bc',
    muted: '#98a2b3',
    hair: '#e8ebf0',
    soft: '#f2f4f7'
}

const axis = {
    axisLine: { lineStyle: { color: PALETTE.hair } },
    axisTick: { show: false },
    axisLabel: { color: PALETTE.muted, fontSize: 10, hideOverlap: true },
    splitLine: { lineStyle: { color: PALETTE.soft } }
}

const tooltip = {
    trigger: 'axis',
    backgroundColor: 'rgba(255,255,255,0.97)',
    borderColor: PALETTE.hair,
    borderWidth: 1,
    padding: [7, 10],
    textStyle: { color: '#344054', fontSize: 11 },
    axisPointer: { type: 'line', lineStyle: { color: PALETTE.muted, type: 'dashed' } }
}

// 折线图: 平滑 + 极淡的填充带, 序列少的时候一眼能看出趋势
export function lineSeries(name, data, color, area) {
    return {
        name,
        type: 'line',
        data,
        smooth: true,
        showSymbol: false,
        lineStyle: { width: 2, color },
        itemStyle: { color },
        areaStyle: area ? { color: area, opacity: 1 } : undefined
    }
}

// 时间序列图: 传入 labels + 多个序列, 返回完整 option
export function timeSeriesOption(labels, series, opts) {
    const options = opts || {}
    return {
        color: series.map((item) => item.lineStyle && item.lineStyle.color).filter(Boolean),
        tooltip: Object.assign({}, tooltip, { valueFormatter: options.valueFormatter }),
        legend: series.length > 1
            ? { top: 0, right: 0, icon: 'roundRect', itemWidth: 8, itemHeight: 8, textStyle: { color: PALETTE.muted, fontSize: 10 } }
            : undefined,
        // right 留够最后一条时间刻度的半宽, 否则 09:33:29 会被裁成 09:33:2
        grid: { left: 46, right: 28, top: series.length > 1 ? 26 : 12, bottom: 22, containLabel: true },
        xAxis: Object.assign({ type: 'category', boundaryGap: false, data: labels }, axis),
        yAxis: Object.assign({ type: 'value', minInterval: options.minInterval }, axis),
        animationDuration: 240,
        series
    }
}

// 环形图: 中心放合计值, 用于内存构成 / 键类型分布
export function donutOption(items, centerLabel, centerValue) {
    const total = items.reduce((sum, item) => sum + item.value, 0)
    return {
        tooltip: {
            trigger: 'item',
            backgroundColor: 'rgba(255,255,255,0.97)',
            borderColor: PALETTE.hair,
            borderWidth: 1,
            textStyle: { color: '#344054', fontSize: 11 },
            formatter: '{b}<br/>{c} ({d}%)'
        },
        legend: {
            bottom: 0,
            icon: 'roundRect',
            itemWidth: 8,
            itemHeight: 8,
            textStyle: { color: PALETTE.muted, fontSize: 10 }
        },
        title: {
            text: centerValue,
            subtext: centerLabel,
            // left: 'center' 已经居中整个标题块; 再写 textAlign: 'center'
            // 会让文字在块内二次居中, 结果整体向左偏
            left: 'center',
            top: '34%',
            textStyle: { color: '#0d1424', fontSize: 16, fontWeight: 600 },
            subtextStyle: { color: PALETTE.muted, fontSize: 10 }
        },
        series: [
            {
                type: 'pie',
                radius: ['58%', '76%'],
                center: ['50%', '44%'],
                avoidLabelOverlap: true,
                itemStyle: { borderColor: '#fff', borderWidth: 2 },
                label: { show: false },
                labelLine: { show: false },
                data: total === 0 ? [{ name: '暂无数据', value: 1, itemStyle: { color: PALETTE.hair } }] : items
            }
        ]
    }
}

// 横向条形图: 命令占比这类长尾数据比饼图好读
export function barOption(labels, values, color) {
    return {
        tooltip: Object.assign({}, tooltip, { axisPointer: { type: 'shadow' } }),
        grid: { left: 8, right: 16, top: 8, bottom: 8, containLabel: true },
        xAxis: Object.assign({ type: 'value' }, axis),
        yAxis: Object.assign({ type: 'category', data: labels, inverse: true }, axis, { splitLine: { show: false } }),
        series: [
            {
                type: 'bar',
                data: values,
                barMaxWidth: 14,
                itemStyle: { color, borderRadius: [0, 3, 3, 0] }
            }
        ]
    }
}
