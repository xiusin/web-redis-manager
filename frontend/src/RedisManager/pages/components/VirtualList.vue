<template>
    <div ref="viewport" class="virt-list" :style="{ height: height }" @scroll="onScroll">
        <div class="virt-list-phantom" :style="{ height: totalHeight + 'px' }"></div>
        <div class="virt-list-content" :style="{ transform: 'translateY(' + offset + 'px)' }">
            <div v-for="item in visibleItems" :key="item.index" class="virt-list-item"
                :style="{ height: itemSize + 'px' }" :class="{ active: item.index === activeIndex }"
                @click="onSelect(item.index, item.data)">
                <span class="virt-list-kind" :style="{ background: hueOf(item.data) }"></span>
                <span class="virt-list-title" :title="item.data">{{ item.data }}</span>
                <Icon v-if="removable" class="virt-list-remove" type="md-trash"
                    @click.native.stop="onRemove(item.data)" />
            </div>
        </div>
        <div class="virt-list-empty" v-if="items.length === 0">没有匹配的 key<br />换个过滤条件试试</div>
    </div>
</template>

<script>
// 定高虚拟滚动: 只渲染可视区及缓冲区的行, 避免大 key 列表一次性创建上万个 DOM 节点
export default {
    name: 'VirtualList',
    props: {
        items: {
            type: Array,
            default: () => []
        },
        itemSize: {
            type: Number,
            default: 28
        },
        buffer: {
            type: Number,
            default: 6
        },
        height: {
            type: String,
            default: '100%'
        },
        activeIndex: {
            type: Number,
            default: -1
        },
        removable: {
            type: Boolean,
            default: false
        }
    },
    data() {
        return {
            scrollTop: 0,
            viewportHeight: 0
        }
    },
    computed: {
        totalHeight() {
            return this.items.length * this.itemSize
        },
        startIndex() {
            return Math.max(0, Math.floor(this.scrollTop / this.itemSize) - this.buffer)
        },
        endIndex() {
            const count = Math.ceil(this.viewportHeight / this.itemSize) + this.buffer * 2
            return Math.min(this.items.length, this.startIndex + count)
        },
        offset() {
            return this.startIndex * this.itemSize
        },
        visibleItems() {
            const list = []
            for (let i = this.startIndex; i < this.endIndex; i++) {
                list.push({ index: i, data: this.items[i] })
            }
            return list
        }
    },
    watch: {
        // 列表被过滤/切换后回到顶部, 避免停在空白区域
        items() {
            this.$nextTick(this.scrollToTop)
        }
    },
    mounted() {
        this.measure()
        window.addEventListener('resize', this.measure)
    },
    beforeDestroy() {
        window.removeEventListener('resize', this.measure)
    },
    methods: {
        measure() {
            if (this.$refs.viewport) {
                this.viewportHeight = this.$refs.viewport.clientHeight
            }
        },
        scrollToTop() {
            if (this.$refs.viewport) {
                this.$refs.viewport.scrollTop = 0
            }
            this.scrollTop = 0
        },
        onScroll(e) {
            this.scrollTop = e.target.scrollTop
        },
        // 由 key 的命名前缀算一个稳定色相: 长列表靠颜色分区, 比逐条读名字快
        hueOf(key) {
            const head = String(key || '').split(/[:._-]/)[0].toLowerCase()
            let h = 0
            for (let i = 0; i < head.length; i++) h = (h * 31 + head.charCodeAt(i)) % 360
            return 'hsl(' + h + ', 58%, 58%)'
        },
        onSelect(index, data) {
            this.$emit('on-select', index, data)
        },
        onRemove(data) {
            this.$emit('on-remove', data)
        }
    }
}
</script>

<style scoped lang="less" rel="stylesheet/less">
@import '../../theme.less';

.virt-list {
    position: relative;
    overflow-y: auto;
    overflow-x: hidden;
    will-change: transform;
    padding: 4px 0;
}

.virt-list-phantom {
    position: absolute;
    left: 0;
    top: 0;
    right: 0;
    z-index: -1;
}

.virt-list-content {
    position: absolute;
    left: 6px;
    right: 6px;
    top: 4px;
}

// 行: 无分隔线, 靠 hover / 选中底色和左侧指示条区分, 长列表才不吵
.virt-list-item {
    position: relative;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0 8px 0 9px;
    box-sizing: border-box;
    border-radius: @radius-sm;
    font-family: @font-mono;
    font-size: 12px;
    color: @ink-600;
    cursor: pointer;
    user-select: none;
    transition: background-color 0.12s ease, color 0.12s ease;

    &:hover {
        background: @ink-50;
        color: @ink-900;

        .virt-list-remove {
            opacity: 1;
        }
    }

    &.active {
        background: @brand-soft;
        color: @brand-active;
        font-weight: 600;

        &::before {
            content: '';
            position: absolute;
            left: 0;
            top: 6px;
            bottom: 6px;
            width: 2px;
            border-radius: 0 2px 2px 0;
            background: @brand;
        }

        .virt-list-kind {
            opacity: 1;
        }
    }
}

.virt-list-title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    letter-spacing: -0.01em;
}

// 命名空间色点: 弱存在感, 只在扫视时起作用
.virt-list-kind {
    flex: 0 0 5px;
    width: 5px;
    height: 5px;
    border-radius: 50%;
    opacity: 0.5;
    transition: opacity 0.12s ease;
}

.virt-list-item:hover .virt-list-kind {
    opacity: 0.85;
}

.virt-list-remove {
    flex: 0 0 auto;
    opacity: 0;
    color: @ink-300;
    font-size: 13px;
    transition: opacity 0.12s ease, color 0.12s ease;

    &:hover {
        color: @danger;
    }
}

.virt-list-empty {
    padding: 40px 16px;
    text-align: center;
    color: @ink-300;
    font-family: @font-sans;
    font-size: 12px;
    line-height: 1.8;
}
</style>
