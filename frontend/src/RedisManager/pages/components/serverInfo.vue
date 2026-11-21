<template>
    <div class="server-info">
        <div class="server-info__bar">
            <span class="title"><Icon type="md-code-working" /> INFO 原文</span>
            <span class="count">{{ filteredSections.length }} / {{ sections.length }} 个分组</span>
            <span class="spacer"></span>
            <Input v-model="keyword" size="small" placeholder="过滤分组或内容" clearable style="width: 220px" />
            <Button size="small" icon="md-copy" :disabled="!sections.length" @click="copyAll">复制全部</Button>
        </div>

        <div class="server-info__list" v-if="filteredSections.length">
            <Collapse :value="activePanels" @on-change="onPanelChange">
                <Panel v-for="section in filteredSections" :key="section.key" :name="section.key">
                    <span class="section-title">{{ section.key }}</span>
                    <span class="section-meta">{{ section.lines }} 项</span>
                    <pre slot="content">{{ section.content }}</pre>
                </Panel>
            </Collapse>
        </div>
        <div class="server-info__empty" v-else>
            <Icon type="md-document" />
            {{ sections.length ? '没有匹配的 INFO 分组' : '暂无 INFO 数据，等待采样...' }}
        </div>
    </div>
</template>

<script>
import { copyText } from '../utils/clipboard'

export default {
    name: 'ServerInfo',
    props: {
        serverInfo: {
            type: Object,
            default: () => ({})
        }
    },
    data() {
        return {
            keyword: '',
            activePanels: []
        }
    },
    computed: {
        sections() {
            return Object.keys(this.serverInfo || {}).map((key) => {
                const content = String(this.serverInfo[key] || '')
                const lines = content.split('\n').filter((line) => line.trim() !== '').length
                return { key, content, lines }
            })
        },
        filteredSections() {
            const word = this.keyword.trim().toLowerCase()
            if (!word) return this.sections
            return this.sections.filter((section) =>
                section.key.toLowerCase().indexOf(word) > -1 ||
                section.content.toLowerCase().indexOf(word) > -1
            )
        }
    },
    watch: {
        // INFO 每 2 秒刷新一次, 不能每次采样都把用户展开的分组收起来
        sections(list) {
            if (!list.length) {
                this.activePanels = []
                return
            }
            if (this.keyword.trim()) {
                this.activePanels = this.filteredSections.map((section) => section.key)
                return
            }
            const valid = this.activePanels.filter((key) => list.some((section) => section.key === key))
            this.activePanels = valid.length ? valid : [list[0].key]
        },
        keyword() {
            if (!this.keyword.trim()) {
                this.activePanels = this.sections.length ? [this.sections[0].key] : []
                return
            }
            this.activePanels = this.filteredSections.map((section) => section.key)
        }
    },
    methods: {
        onPanelChange(value) {
            this.activePanels = value
        },
        copyAll() {
            const text = this.sections.map((section) => '# ' + section.key + '\n' + section.content).join('\n\n')
            copyText(text, this.constructor)
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';

.server-info {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    gap: 10px;

    &__bar {
        display: flex;
        align-items: center;
        gap: 8px;
        flex: 0 0 auto;
        padding: 8px 12px;
        border: 1px solid @line;
        border-radius: @radius;
        background: @surface;
        box-shadow: @shadow-xs;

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

        .count {
            padding: 1px 7px;
            border-radius: 99px;
            background: @ink-50;
            color: @ink-400;
            font-family: @font-mono;
            font-size: 10px;
            line-height: 16px;
        }

        .spacer {
            flex: 1;
        }

        .ivu-input {
            height: 28px;
        }
    }

    &__list {
        flex: 1;
        min-height: 0;
        overflow-y: auto;

        .ivu-collapse {
            border: 1px solid @line;
            border-radius: @radius;
            background: @surface;
            overflow: hidden;
        }

        .ivu-collapse-item {
            border-bottom: 1px solid @ink-75;

            &:last-child {
                border-bottom: none;
            }
        }

        .ivu-collapse-header {
            display: flex;
            align-items: center;
            gap: 8px;
            height: 40px;
            padding: 0 12px;
            color: @ink-700;
            font-size: 12px;
            font-weight: 600;
            background: @surface;

            > i {
                margin-right: 0;
                color: @ink-300;
            }
        }

        .section-title {
            flex: 1;
            min-width: 0;
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
            font-family: @font-mono;
        }

        .section-meta {
            color: @ink-300;
            font-family: @font-mono;
            font-size: 10px;
        }

        .ivu-collapse-content,
        .ivu-collapse-content-box {
            padding: 0;
            background: @surface-sunken;
        }

        pre {
            margin: 0;
            padding: 10px 12px;
            border-top: 1px solid @ink-75;
            background: @surface-sunken;
            color: @ink-600;
            font-family: @font-mono;
            font-size: 11.5px;
            line-height: 1.75;
            white-space: pre-wrap;
            word-break: break-all;
            user-select: text;
        }
    }

    &__empty {
        flex: 1;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 8px;
        border: 1px dashed @line;
        border-radius: @radius;
        background: @surface-sunken;
        color: @ink-300;
        font-size: 12px;

        .ivu-icon {
            color: @ink-200;
            font-size: 22px;
        }
    }
}
</style>
