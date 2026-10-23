<template>
    <section class="rdm-keylist">
        <div class="rdm-panel-head">
            <span class="title"><Icon type="md-key" /> Keys</span>
            <span class="meta">
                <template v-if="filter.trim()">匹配 {{ total }} · </template>
                {{ keys.length }}<template v-if="total > keys.length"> / {{ total }}</template>
            </span>
        </div>
        <div class="rdm-keylist__search">
            <Icon class="search-icon" type="ios-search" />
            <Input :value="filter" :placeholder="placeholder" clearable @on-enter="$emit('reload')"
                @input.native="onFilterInput" />
            <Tooltip v-if="filter" content="在服务端按 MATCH 过滤整个 DB, 不是只筛当前已加载的 key" placement="bottom-end">
                <Icon class="search-icon" type="ios-information-circle-outline" />
            </Tooltip>
        </div>
        <div class="rdm-keylist__body">
            <VirtualList v-if="connected" :items="keys" :active-index="activeIndex" removable height="100%"
                @on-select="(index, key) => $emit('select', index, key)" @on-remove="(key) => $emit('remove', key)" />
            <div class="rdm-sidebar__empty" v-else>
                <Icon type="md-key" />
                左侧展开连接并选择 DB<br />这里会列出该库下的 key
            </div>
            <div v-if="cursor !== '0'" class="rdm-keylist__more" @click="$emit('load-more')">
                <Icon type="ios-arrow-down" /> 加载更多（{{ keys.length }}/{{ total }}）
            </div>
            <div v-else-if="total > keys.length" class="rdm-keylist__more is-done">
                已加载全部 {{ keys.length }} 个匹配 key
            </div>
        </div>
    </section>
</template>

<script>
import VirtualList from '../components/VirtualList'

export default {
    name: 'KeyListPanel',
    components: { VirtualList },
    props: {
        keys: { type: Array, default: () => [] },
        total: { type: Number, default: 0 },
        filter: { type: String, default: '' },
        cursor: { type: String, default: '0' },
        activeIndex: { type: Number, default: -1 },
        connected: { type: Boolean, default: false },
        placeholder: { type: String, default: '按模式过滤整个 DB, 例如 user:*' }
    },
    methods: {
        // 用原生 input 事件而不是 iView 的 on-change: 后者在 value 由父级回写时会被反复触发
        onFilterInput(event) {
            this.$emit('update:filter', event.target.value)
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './KeyListPanel.vue.style';
</style>
