<template>
    <main class="rdm-workspace">
        <div class="rdm-loading" v-if="loading">
            <div class="rdm-loading__box">
                <span class="rdm-spinner"></span>
                正在读取
                <span class="key">{{ loadingKey }}</span>
            </div>
        </div>

        <div class="rdm-tabs" v-if="hasTabs">
            <Tabs :value="activeKey" :animated="false" type="line" @on-tab-remove="(key) => $emit('tab-remove', key)">
                <TabPane v-for="(data, key) in tabKeys" closable :name="key" :key="key" :label="tabLabel(key)">
                    <KeyTabDetail :key-name="key" :data="data" :editor-opt="editorOpt" :page-size="pageSize"
                        :search="searchKey" :select-row="selectRow" :loading="loading" @flush="(k) => $emit('flush', k)"
                        @rename="(k) => $emit('rename', k)" @ttl="(k, d) => $emit('ttl', k, d)"
                        @move="(k) => $emit('move', k)" @remove-key="(k) => $emit('remove-key', k)"
                        @export-key="(k) => $emit('export-key', k)"
                        @save-value="(k, d) => $emit('save-value', k, d)" @save-row="(k, d) => $emit('save-row', k, d)"
                        @row-select="(row, index, key, tab) => $emit('row-select', row, index, key, tab)"
                        @add-row="(k, d) => $emit('add-row', k, d)" @remove-row="(k, d) => $emit('remove-row', k, d)"
                        @change-page="(page, data, key) => $emit('change-page', page, data, key)"
                        @search="(k) => $emit('search', k)"
                        @update:search="onSearchChange" />
                </TabPane>
            </Tabs>
        </div>

        <EmptyState v-else />

        <slot></slot>
    </main>
</template>

<script>
import KeyTabDetail from './KeyTabDetail'
import EmptyState from './EmptyState'

export default {
    name: 'KeyWorkspace',
    components: { KeyTabDetail, EmptyState },
    props: {
        hasTabs: { type: Boolean, default: false },
        tabKeys: { type: Object, default: () => ({}) },
        activeKey: { type: String, default: '' },
        editorOpt: { type: Object, required: true },
        pageSize: { type: Number, default: 50 },
        searchKey: { type: String, default: '' },
        selectRow: { type: Object, default: () => ({}) },
        loading: { type: Boolean, default: false },
        loadingKey: { type: String, default: '' },
        // 标签标题格式化: 桌面端保留全名, 浏览器端截断
        tabLabel: { type: Function, default: (key) => key }
    },
    methods: {
        onSearchChange(key, val) {
            this.$emit('update:search', key, val)
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './KeyWorkspace.vue.style';
</style>
