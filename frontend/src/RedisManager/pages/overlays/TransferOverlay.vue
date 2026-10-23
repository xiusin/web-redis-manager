<template>
    <OverlayPanel :title="isExport ? '导出数据' : '导入数据'" icon="md-swap"
        :desc="isExport ? '把 key 或整个 DB 导出为可读 JSON, 或 Redis 原生载荷' : '粘贴或选择导出文件, 预览确认后再落库'"
        @close="$emit('close')">
        <div class="rdm-transfer">
            <!-- 左: 参数 -->
            <div class="rdm-transfer__form">
                <div class="block">
                    <div class="block__title">
                        <span>格式</span>
                    </div>
                    <RadioGroup :value="format" type="button" size="small"
                        @on-change="(val) => $emit('update:format', String(val))">
                        <Radio label="json">可读 JSON</Radio>
                        <Radio label="rdb">原生 RDB 载荷</Radio>
                    </RadioGroup>
                    <p class="hint">
                        <template v-if="format === 'json'">
                            按类型展开成明文, 可读可改; 小数分值、空元素、stream 的 ID 都原样保留。
                        </template>
                        <template v-else>
                            DUMP 出来的二进制序列化结果(base64), 与 Redis 内部编码完全一致, 适合跨实例无损迁移。
                        </template>
                    </p>
                </div>

                <template v-if="isExport">
                    <div class="block">
                        <div class="block__title"><span>范围</span></div>
                        <div class="scope">
                            <span class="scope__key" :title="transferKey">{{ transferKey || '整个 DB ' + dbIndex }}</span>
                            <span class="scope__meta" v-if="transferKey">单个 key</span>
                            <span class="scope__meta" v-else>按过滤条件导出</span>
                        </div>
                        <Form :label-width="60" class="tight" v-if="!transferKey">
                            <FormItem label="匹配">
                                <Input :value="filter" placeholder="留空导出整库, 例如 user:*"
                                    @input.native="(e) => $emit('update:filter', e.target.value)" />
                            </FormItem>
                        </Form>
                        <p class="hint">单次最多导出 5000 个 key, 超过请缩小过滤条件。</p>
                    </div>
                    <Button type="primary" long icon="md-download" :loading="loading" @click="$emit('export')">
                        开始导出
                    </Button>
                </template>

                <template v-else>
                    <div class="block">
                        <div class="block__title"><span>来源</span></div>
                        <div class="file">
                            <Button size="small" icon="md-folder-open" @click="pickFile">选择文件</Button>
                            <span class="file__name" v-if="fileName" :title="fileName">{{ fileName }}</span>
                            <span class="file__name is-empty" v-else>未选择, 也可以直接粘贴</span>
                        </div>
                        <!-- 真正的 file input 由父级提供 id, 避免为它单独开一个事件链 -->
                        <input ref="file" type="file" accept=".json,.rdb,application/json" class="hidden-file"
                            @change="(e) => $emit('file-change', e)" />
                    </div>

                    <div class="block">
                        <div class="block__title"><span>目标</span></div>
                        <Form :label-width="60" class="tight">
                            <FormItem label="DB">
                                <Select :value="targetDb" @on-change="onTargetChange">
                                    <Option v-for="n in dbCount" :key="'todb-' + (n - 1)" :value="n - 1">
                                        DB({{ n - 1 }})
                                    </Option>
                                </Select>
                            </FormItem>
                            <FormItem label="已存在">
                                <Checkbox :value="overwrite" @on-change="onOverwriteChange">覆盖同名 key</Checkbox>
                            </FormItem>
                        </Form>
                        <p class="hint is-warn" v-if="overwrite">
                            覆盖会先删除目标 key 再重建。若类型不同, 原内容会一并丢弃。
                        </p>
                    </div>

                    <Button long icon="md-search" :loading="loading" @click="$emit('preview')">预览影响</Button>
                    <Button long type="primary" icon="md-cloud-upload" :loading="loading" class="mt" @click="$emit('import')">
                        确认导入
                    </Button>
                </template>
            </div>

            <!-- 右: 内容 / 预览 -->
            <div class="rdm-transfer__body">
                <template v-if="isExport">
                    <div class="body-head">
                        <span class="title">导出结果</span>
                        <span class="meta" v-if="result">{{ result.length }} 字符</span>
                        <span class="spacer"></span>
                        <Button size="small" :disabled="!result" icon="md-copy" @click="$emit('copy')">复制</Button>
                        <Button size="small" :disabled="!result" icon="md-download" @click="$emit('download')">下载文件</Button>
                    </div>
                    <div class="pane">
                        <codemirror v-if="result" :value="result" :options="readonlyOpt" />
                        <div class="pane__empty" v-else>
                            点击「开始导出」后, 这里显示导出内容预览
                        </div>
                    </div>
                </template>

                <template v-else>
                    <div class="body-head">
                        <span class="title">导入内容</span>
                        <span class="spacer"></span>
                        <span class="meta" v-if="preview">新建 {{ preview.create }} · 覆盖 {{ preview.overwrite }} · 跳过 {{ preview.skip }}</span>
                    </div>
                    <div class="pane pane--split">
                        <textarea class="paste" :value="content" placeholder="粘贴导出的 JSON, 或在上方选择文件"
                            @input="(e) => $emit('update:content', e.target.value)"></textarea>
                        <div class="preview">
                            <div class="preview__head">
                                <span>影响预览</span>
                                <span class="meta" v-if="preview && preview.total">共 {{ preview.total }} 个 key</span>
                            </div>
                            <div class="preview__body">
                                <div class="preview__empty" v-if="preview && preview.native">
                                    原生载荷无法逐条列出落库动作, 将以 RESTORE REPLACE 写入 DB({{ targetDb }})
                                </div>
                                <ul v-else-if="preview && preview.items && preview.items.length">
                                    <li v-for="item in preview.items" :key="item.key" :class="'is-' + item.action">
                                        <span class="act">{{ actionText(item.action) }}</span>
                                        <span class="key" :title="item.key">{{ item.key }}</span>
                                        <span class="type">{{ item.type }}</span>
                                        <span class="n">{{ item.items }} 条</span>
                                        <span class="ttl" v-if="item.ttl > 0">TTL {{ item.ttl }}s</span>
                                        <span class="reason" v-if="item.reason">{{ item.reason }}</span>
                                    </li>
                                </ul>
                                <div class="preview__empty" v-else>
                                    点击「预览影响」查看目标库里会发生什么
                                </div>
                            </div>
                        </div>
                    </div>
                </template>

                <div class="result" v-if="result && !isExport">
                    <pre>{{ result }}</pre>
                </div>
            </div>
        </div>
    </OverlayPanel>
</template>

<script>
import { codemirror } from 'vue-codemirror'
import OverlayPanel from './OverlayPanel'
import { editorOptions } from '../utils/editor'

export default {
    name: 'TransferOverlay',
    components: { OverlayPanel, codemirror },
    props: {
        mode: { type: String, default: 'export' },
        format: { type: String, default: 'json' },
        transferKey: { type: String, default: '' },
        filter: { type: String, default: '' },
        dbIndex: { type: Number, default: 0 },
        dbCount: { type: Number, default: 0 },
        content: { type: String, default: '' },
        targetDb: { type: Number, default: 0 },
        overwrite: { type: Boolean, default: false },
        fileName: { type: String, default: '' },
        preview: { type: Object, default: null },
        result: { type: String, default: '' },
        loading: { type: Boolean, default: false }
    },
    data() {
        return {
            readonlyOpt: Object.assign({}, editorOptions, { readOnly: true, mode: 'javascript' })
        }
    },
    computed: {
        isExport() {
            return this.mode === 'export'
        }
    },
    methods: {
        actionText(action) {
            return { create: '新建', overwrite: '覆盖', skip: '跳过' }[action] || action
        },
        onTargetChange(val) {
            this.$emit('update:targetDb', val)
            this.$emit('option-change')
        },
        onOverwriteChange(val) {
            this.$emit('update:overwrite', val)
            this.$emit('option-change')
        },
        // 父级选文件时直接点这个隐藏 input
        pickFile() {
            if (this.$refs.file) this.$refs.file.click()
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './TransferOverlay.vue.style';
</style>
