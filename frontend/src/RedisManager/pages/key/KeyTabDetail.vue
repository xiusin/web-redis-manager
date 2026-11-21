<template>
    <div class="rdm-tabpane">
        <!-- 工具条: key 元信息 + 操作 -->
        <div class="rdm-toolbar">
            <div class="rdm-toolbar__key">
                <span class="rdm-tag" :class="'rdm-tag--' + (data.type || 'default')">{{ data.type }}</span>
                <span class="key-text" :title="keyName">{{ keyName }}</span>
            </div>
            <span class="rdm-chip"><span class="label">TTL</span>{{ data.ttl }}</span>
            <span class="rdm-chip" v-if="data.count !== undefined">
                <span class="label">Size</span>{{ data.count }}
            </span>
            <div class="rdm-toolbar__spacer"></div>
            <div class="rdm-toolbar__ops">
                <Button size="small" :loading="loading" icon="md-refresh" @click="$emit('flush', keyName)">刷新</Button>
                <span class="op-sep"></span>
                <Button size="small" :loading="loading" icon="md-create" @click="$emit('rename', keyName)">重命名</Button>
                <Button size="small" :loading="loading" icon="md-timer" @click="$emit('ttl', keyName, data)">TTL</Button>
                <Button size="small" :loading="loading" icon="md-swap" @click="$emit('move', keyName)">Move</Button>
                <Button size="small" icon="md-download" title="导出这个 key"
                    @click="$emit('export-key', keyName)">导出</Button>
                <span class="op-sep"></span>
                <Button size="small" class="is-danger" :loading="loading" icon="md-trash"
                    @click="$emit('remove-key', keyName)">删除</Button>
            </div>
        </div>

        <!-- string 类型 -->
        <div v-if="data.type === 'string'" class="rdm-editor">
            <div class="rdm-editor__head">
                <span class="label">值</span>
                <span class="hint">
                    <template v-if="data.data">{{ data.data.length }} 字符</template>
                    <template v-else>空字符串</template>
                </span>
                <span class="spacer"></span>
                <span class="hint">编辑后点击保存生效</span>
            </div>
            <div class="rdm-editor__body">
                <codemirror v-model="data.data" :options="editorOpt" />
            </div>
            <div class="rdm-editor__foot">
                <span class="hint">修改后需手动保存</span>
                <Button size="small" type="primary" icon="md-checkmark" :loading="loading"
                    @click="$emit('save-value', keyName, data)">保存修改</Button>
            </div>
        </div>

        <!-- 集合类型 -->
        <div v-else class="rdm-split">
            <div class="rdm-split__main">
                <div class="rdm-tablewrap">
                    <Table :highlightRow="false" :columns="columns" :data="rows" :row-class-name="rowClassName"
                        @on-row-click="(row, index) => $emit('row-select', row, index, keyName, data)" />
                </div>
                <!-- 选中行的完整内容编辑区 -->
                <div class="rdm-roweditor">
                    <div class="rdm-roweditor__head">
                        <span class="title">行内容</span>
                        <span class="row-key" v-if="hasSelection && selectRow.key && rowKeyLabel">{{ rowKeyLabel }}: {{ selectRow.key }}</span>
                        <span class="spacer"></span>
                        <Button size="small" type="primary" icon="md-checkmark" :loading="loading"
                            @click="$emit('save-row', keyName, data)">保存修改</Button>
                    </div>
                    <div v-if="!hasSelection" class="rdm-roweditor__hint">
                        在上方表格中点击一行, 这里可以编辑该行的完整内容
                    </div>
                    <codemirror v-else v-model="selectRow.value" :options="editorOpt" />
                </div>
            </div>
            <div class="rdm-split__side">
                <div class="rdm-sideblock">
                    <div class="rdm-sideblock__title">
                        <span>操作</span>
                        <Icon type="md-options" />
                    </div>
                    <div class="stack">
                        <Alert v-if="data.count > pageSize" type="warning">
                            共 {{ data.count }} 条，分页浏览（每页 {{ pageSize }} 条）
                        </Alert>
                        <Button long size="small" icon="md-add" @click="$emit('add-row', keyName, data)">插入一行</Button>
                        <Button long size="small" icon="md-remove" @click="$emit('remove-row', keyName, data)">删除选中行</Button>
                    </div>
                </div>
                <div class="rdm-sideblock">
                    <div class="rdm-sideblock__title">
                        <span>分页 / 检索</span>
                        <Icon type="md-funnel" />
                    </div>
                    <div class="stack">
                        <Input :value="search" placeholder="检索内容, 回车或停顿即生效" clearable
                            @on-enter="$emit('search', keyName)" @input.native="onSearchInput" />
                        <Page v-if="data.count > 0" :current="data.current" :page-size="pageSize" :total="data.count"
                            :transfer="true" simple style="text-align:center"
                            @on-change="(page) => $emit('change-page', page, data, keyName)" />
                        <span class="page-hint">
                            <template v-if="search">
                                匹配 {{ data.count || 0 }} 条 · 第 {{ data.current || 1 }} / {{ pageTotal }} 页
                            </template>
                            <template v-else>
                                第 {{ data.current || 1 }} 页 · 共 {{ pageTotal }} 页
                            </template>
                        </span>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<script>
import { codemirror } from 'vue-codemirror'
import { formatRows, getColumns } from '../utils/format'

export default {
    name: 'KeyTabDetail',
    components: { codemirror },
    props: {
        keyName: { type: String, required: true },
        data: { type: Object, default: () => ({}) },
        editorOpt: { type: Object, required: true },
        pageSize: { type: Number, default: 50 },
        search: { type: String, default: '' },
        selectRow: { type: Object, default: () => ({}) },
        loading: { type: Boolean, default: false }
    },
    computed: {
        // list / set 的行没有 field, 只有 value: 判断"有没有选中行"不能看 key 是否存在
        hasSelection() {
            const sel = this.selectRow || {}
            return sel.tabKey === this.keyName && sel.tabKey !== undefined
        },
        columns() {
            return getColumns(this.data.type)
        },
        // zset 的第二列是分数, stream 是消息 ID, 不要再统一写成 field
        rowKeyLabel() {
            switch (this.data.type) {
                case 'zset': return 'score'
                case 'stream': return 'id'
                case 'hash': return 'field'
                default: return ''
            }
        },
        // 服务端已按页返回, 这里只做行整形
        rows() {
            return formatRows(this.data.type, this.data.data)
        },
        pageTotal() {
            return Math.max(1, Math.ceil((this.data.count || 0) / this.pageSize))
        }
    },
    methods: {
        // 用原生 input 事件而不是 iView 的 on-change: 后者在 value 由父级回写时会被反复触发
        onSearchInput(event) {
            this.$emit('update:search', this.keyName, event.target.value)
        },
        // 选中行的底色跟着数据走, 而不是跟着行号走
        rowClassName(row) {
            const sel = this.selectRow
            if (!sel || !sel.tabKey || sel.tabKey !== this.keyName) return ''
            if (sel.rowKey !== undefined && sel.rowKey !== null) {
                return String(row.key) === String(sel.rowKey) ? 'rdm-row--active' : ''
            }
            return row.value === sel.value ? 'rdm-row--active' : ''
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './KeyTabDetail.vue.style';
</style>
