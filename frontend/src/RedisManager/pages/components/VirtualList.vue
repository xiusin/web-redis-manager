<template>
    <div ref="viewport" class="virt-list" :style="{ height: height }" @scroll="onScroll">
        <div class="virt-list-phantom" :style="{ height: totalHeight + 'px' }"></div>
        <div class="virt-list-content" :style="{ transform: 'translateY(' + offset + 'px)' }">
            <div v-for="item in visibleItems" :key="item.index" class="virt-list-item"
                :style="{ height: itemSize + 'px' }" :class="{ active: item.index === activeIndex }"
                @click="onSelect(item.index, item.data)">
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
    padding: 4px 6px;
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

.virt-list-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 8px;
    box-sizing: border-box;
    border-radius: @radius-sm;
    font-family: @font-mono;
    font-size: 12px;
    color: @ink-600;
    cursor: pointer;
    transition: background-color 0.12s ease, color 0.12s ease;

    &:hover {
        background: @ink-50;
        color: @ink-900;
    }

    &.active {
        background: @brand-soft;
        color: @brand;
        font-weight: 500;
    }
}

.virt-list-title {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.virt-list-remove {
    visibility: hidden;
    flex: 0 0 auto;
    margin-left: 6px;
    color: @ink-300;
    font-size: 13px;
    transition: color 0.12s ease;

    &:hover {
        color: @danger;
    }
}

.virt-list-item:hover .virt-list-remove {
    visibility: visible;
}

.virt-list-empty {
    padding: 28px 12px;
    text-align: center;
    color: @ink-300;
    font-family: @font-sans;
    font-size: 12px;
    line-height: 1.9;
}
</style>
