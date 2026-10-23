<template>
    <div ref="viewport" class="virt-list" :style="{ height: height }" @scroll="onScroll">
        <div class="virt-list-phantom" :style="{ height: totalHeight + 'px' }"></div>
        <div class="virt-list-content" :style="{ transform: 'translateY(' + offset + 'px)' }">
            <div v-for="item in visibleItems" :key="item.index" class="virt-list-item" :style="{ height: itemSize + 'px' }"
                :class="{ active: item.index === activeIndex }" @click="onSelect(item.index, item.data)">
                <div class="virt-list-title">{{ item.data }}</div>
                <Icon v-if="removable" class="virt-list-remove" type="ios-trash-outline" @click.native.stop="onRemove(item.data)" />
            </div>
        </div>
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

<style scoped>
.virt-list {
    position: relative;
    overflow-y: auto;
    overflow-x: hidden;
    will-change: transform;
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
    left: 0;
    right: 0;
    top: 0;
}

.virt-list-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 8px;
    box-sizing: border-box;
    font-size: 12px;
    color: #515a6e;
    cursor: pointer;
}

.virt-list-item:hover,
.virt-list-item.active {
    background: #f7f7f7;
}

.virt-list-title {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.virt-list-remove {
    visibility: hidden;
    color: #ed4014;
}

.virt-list-item:hover .virt-list-remove {
    visibility: visible;
}
</style>
