<template>
    <div class="rdm">
        <AppTopbar :is-desktop="isQtWebView()" :connection-id="currentConnectionId" :connection="currentConnection"
            :db-index="currentDbIndex" @new-connection="showLoginModal" @info="openInfoTab" @pubsub="openPubSubTab"
            @cli="showCliModal" @export="openExportPanel('')" @import="openImportPanel" />

        <div class="rdm-body">
            <AppSidebar v-if="!isQtWebView()" ref="sidebar" :tree="connectionTreeList" :load-data="loadData"
                @new-connection="showLoginModal" />

            <KeyListPanel :keys="keysList" :total="currentTotalKeyNum" :filter="keyFilter" :cursor="keyCursor"
                :active-index="activeKeyIndex" :connected="currentConnectionId !== '' && currentDbIndex > -1"
                :placeholder="keyFilterPlaceholder" @update:filter="keyFilter = $event"
                @reload="reloadKeys" @select="selectKey" @remove="removeKey" @load-more="loadMoreKeys" />

            <KeyWorkspace :has-tabs="hasTabs" :tab-keys="currentTabKeys()" :active-key="currentKey"
                :editor-opt="editorOpt" :page-size="pageSize" :search-key="searchKey"
                :select-row="currentSelectRowData" :loading="keyLoading" :loading-key="currentLoadingKey"
                :tab-label="tabLabel" @tab-remove="handleTabRemove" @flush="flushKey" @rename="renameKey"
                @ttl="setTTL" @move="showMoveKeyModal" @remove-key="removeKey"
                @save-value="onSaveValue" @save-row="onSaveRow" @row-select="getRowData"
                @export-key="openExportPanel"
                @add-row="addRow" @remove-row="removeRow" @change-page="changePage" @search="applySearch"
                @update:search="onSearchChange">
                <PubSubOverlay v-if="currentConnectionId !== '' && pubsubModal" :channels="channels"
                    :selected-channel="selectedChannel" :custom-channel="customChannel" :msg="channelMsg"
                    :messages="chanMegs[getPubSubTabKey()] || []" :input-name="currentConnection + 'input'"
                    @update:selectedChannel="selectedChannel = $event" @update:customChannel="customChannel = $event"
                    @update:msg="channelMsg = $event" @send="sendToChannel" @close="pubsubModal = false" />

                <TransferOverlay v-if="currentConnectionId !== '' && transferVisible" :mode="transferMode"
                    :format="transferFormat" :transfer-key="transferKey" :filter="transferFilter"
                    :db-index="currentDbIndex" :db-count="connectionDbNums[currentConnectionId] || 0"
                    :content="transferContent" :target-db="transferTargetDb" :overwrite="transferOverwrite"
                    :file-name="transferFileName" :preview="transferPreview" :result="transferResult"
                    :loading="transferLoading" @update:format="transferFormat = $event"
                    @update:filter="transferFilter = $event" @update:content="transferContent = $event"
                    @update:targetDb="transferTargetDb = $event" @update:overwrite="transferOverwrite = $event"
                    @option-change="onImportOptionChange" @file-change="onImportFile"
                    @export="runExport" @preview="previewImport" @import="runImport"
                    @download="downloadExport" @copy="copyExport" @close="transferVisible = false" />

                <OverlayPanel v-if="currentConnectionId !== '' && infoModal" title="服务监控" icon="md-pulse"
                    :desc="currentConnection" :closable="false">
                    <info-tabs ref="infoTabs" :current-connection-id.sync="currentConnectionId"
                        :current-connection-index="currentDbIndex" :read-only="currentReadonly" />
                </OverlayPanel>
            </KeyWorkspace>
        </div>

        <AppStatusbar v-if="!isQtWebView()" :connection-id="currentConnectionId" :connection="currentConnection"
            :db-index="currentDbIndex" :key-count="keysList.length" />

        <AppModals :connection="{ form: formItem, loading: modal_loading }" :connection-visible="connectionModal"
            :ttl="{ key: ttlValue.key, data: ttlValue.data, loading: modal_loading }" :ttl-visible="ttlModal"
            :rename="{ old: renameValue.old, new: renameValue.new, loading: modal_loading }" :rename-visible="renameModal"
            :add-key="{ value: newValue, type: newKeyType, loading: modal_loading }" :add-key-visible="addKeyModal"
            :add-row="{ value: rowValue, data: { type: rowValue.type }, loading: modal_loading }" :add-row-visible="addRowModal"
            :confirm="{ text: confirmModalText }" :confirm-visible="confirmModal"
            :move="{ db: moveKey.db, loading: modal_loading }" :move-visible="moveKey.modal"
            :cli="{ connectionId: currentConnectionId, dbIndex: currentDbIndex }" :cli-visible="showJsonModal"
            :db-count="connectionDbNums[currentConnectionId] || 0" :current-db="currentDbIndex"
            @connection-test="connectionTestHandler" @connection-save="connectionSaveHandler"
            @ttl-ok="onTtlOk" @rename-ok="renameKey" @add-key-ok="addNewKey" @add-row-ok="onAddRowOk"
            @confirm-ok="confirmModalEvent" @move-ok="moveKeyOk" @command="onCliCommand"
            @close="onModalClose" />

        <DbContextMenu v-if="dbMenu.visible" :x="dbMenu.x" :y="dbMenu.y" :db="dbMenu.data"
            :connection="dbMenu.connection" :readonly="dbMenu.readonly"
            @close="closeDbContextMenu" @select="onDbMenuSelect" />
    </div>
</template>

<script>
import Api from '../api'
import InfoTabs from './components/infoTabs'
import AppTopbar from './layout/AppTopbar'
import AppSidebar from './layout/AppSidebar'
import AppStatusbar from './layout/AppStatusbar'
import AppModals from './layout/AppModals'
import KeyListPanel from './key/KeyListPanel'
import KeyWorkspace from './key/KeyWorkspace'
import PubSubOverlay from './overlays/PubSubOverlay'
import OverlayPanel from './overlays/OverlayPanel'
import TransferOverlay from './overlays/TransferOverlay'
import DbContextMenu from './overlays/DbContextMenu'

import sessionMixin, { defaultConnectionForm } from './mixins/sessionMixin'
import pubsubMixin from './mixins/pubsubMixin'
import exportMixin from './mixins/exportMixin'

import { initTransport } from './transport'
import { isQtWebView } from './utils/session'
import { editorOptions } from './utils/editor'
import { smllKey, isEmptyObj, PAGE_SIZE } from './utils/format'
import { copyText } from './utils/clipboard'

export default {
    name: 'MainPage',
    components: {
        AppTopbar,
        AppSidebar,
        AppStatusbar,
        AppModals,
        KeyListPanel,
        KeyWorkspace,
        PubSubOverlay,
        OverlayPanel,
        TransferOverlay,
        DbContextMenu,
        InfoTabs
    },
    mixins: [sessionMixin, pubsubMixin, exportMixin],
    data() {
        return {
            editorOpt: editorOptions,
            keysList: [], // DB的key列表
            keyCursor: '0', // key 列表 SCAN 游标, '0' 表示已到末尾
            keyPageSize: 3000, // 单次拉取的 key 数量
            pageSize: PAGE_SIZE,
            activeKeyIndex: -1, // 当前选中的 key 在列表中的下标
            connectionDbNums: {},
            customChannel: '',
            chanMegs: {}, // 消息内容
            channelMsg: '',
            selectedChannel: '',
            pubsubModal: false,
            showJsonModal: false,
            channels: [],
            newKeyType: 'string',
            searchKey: '',
            currentConnectionId: '',
            buttonLoading: false,
            currentKey: '',
            currentConnection: '',
            currentTitle: '',
            currentDbIndex: -1,
            currentSelectRowData: {}, // 用于行列选择
            currentReadonly: false, // 当前连接是否只读, 由服务端配置决定
            connectionFlags: {}, // 每条连接的配置快照(id -> { readonly, mode })
            currentHandleNodeData: {}, // 用于基于当前操作数据的节点
            formItem: Object.assign(defaultConnectionForm(), { title: '新服务器', ip: '127.0.0.1' }),
            ttlModal: false,
            ttlValue: { data: {}, key: '' },
            rowValue: { data: {}, key: '', score: 100, newRowKey: '', newRowValue: '' },
            newValue: { data: '', key: '', keyorscore: '', db: -1, redis_id: 0 },
            sk: '',
            infoModal: true, // 服务监控默认展示在右侧面板
            connectionListData: [],
            connectionTreeList: [],
            currentLoadingKey: '缓存',
            tabs: {},
            connectionModal: false,
            renameModal: false,
            renameValue: { new: '', old: '' },
            addKeyModal: false,
            addRowModal: false,
            modal_loading: false,
            buttonProps: { size: 'small' },
            keyLoading: false,
            confirmModal: false,
            confirmModalText: '',
            confirmModalEvent: () => {},
            keyFilter: '', // key过滤
            currentTotalKeyNum: 0, // 当前DB的key总数, 结合filter
            currentDbNode: null, // 当前打开的DB节点
            moveKey: { db: -1, modal: false, key: '' },
            pubsubReconnectTimer: null, // websocket 重连定时器
            keyLoadSeq: 0, // key 列表请求序号, 用于丢弃过期响应
            contentPages: {}, // 每个 key 的翻页游标 { history }, 集合靠锚点翻页
            contentLoadSeq: 0, // 集合翻页请求序号
            searchTimers: {}, // 检索输入去抖
            keyFilterTimer: null,
            pubsubRetry: 0,
            pubsubSubscribedId: '', // 已在 websocket 上订阅的连接 id
            // DB 节点的右键菜单(overlays/DbContextMenu.vue)
            dbMenu: { visible: false, x: 0, y: 0, data: null, node: null, root: null, connection: '', readonly: false },
            // 导出/导入浮层状态: 界面在 overlays/TransferOverlay.vue, 逻辑在 mixins/exportMixin.js
            transferVisible: false,
            transferMode: 'export',
            transferFormat: 'json',
            transferKey: '',
            transferFilter: '',
            transferContent: '',
            transferTargetDb: 0,
            transferOverwrite: false,
            transferFileName: '',
            transferPreview: null,
            transferResult: '',
            transferLoading: false
        }
    },
    computed: {
        keyFilterPlaceholder() {
            return '按模式过滤整个 DB, 例如 user:*'
        }
    },
    mounted() {
        window.isQtWebView = false
        this.initWs()
        // 桌面端要等 WebView 就绪, 浏览器端可以立刻拉列表
        const delay = window.require ? 300 : 0
        window.setTimeout(() => {
            this.getConnectionList()
            this.channelWs()
        }, delay)
        if (this.isQtWebView()) this.bindDesktopBridge()
    },
    methods: {
        isQtWebView,
        // 剪贴板工具已经在 utils 里处理了非安全上下文的回退, 这里只补上提示用的 Vue
        $copyText(text) {
            copyText(text, this.constructor)
        },
        smllKey,
        isEmptyObj,
        tabLabel(key) {
            return this.isQtWebView() ? key : this.smllKey(key)
        },
        initWs() {
            if (!window.require) {
                window.astilectron = {}
            }
            initTransport(this)
        },
        // 桌面端从原生侧过来的一批调用: 直接挂在 window 上, 保持旧接口
        bindDesktopBridge() {
            window.changeValue = (nodes) => this.selectChange(nodes)
            window.removeKey = (key) => this.removeKey(key)
            window.showSlowLog = (serverIdx) => {
                this.currentConnectionId = serverIdx
                this.openInfoTab()
            }
            window.flushDB = (serverIdx, dbIdx) => {
                this.currentConnectionId = serverIdx
                this.currentDbIndex = dbIdx
                Api.flushDB({ id: serverIdx, index: dbIdx }, () => {
                    this.confirmModal = false
                    this.clearCurrentTabs()
                })
            }
            window.showAddKeyModal = (serverIdx, dbIdx) => {
                this.showAddKey({ db: dbIdx, redis_id: serverIdx }, { data: {} })
            }
            window.showCliModal = (serverIdx, dbIdx) => {
                this.showJsonModal = false
                this.currentConnectionId = serverIdx
                this.currentDbIndex = dbIdx
                this.showJsonModal = true
            }
        },
        // 子组件只上报"哪个弹窗要关", 状态仍由本组件持有
        onModalClose(name) {
            if (name === 'move') {
                this.moveKey.modal = false
                return
            }
            const flag = {
                connection: 'connectionModal',
                ttl: 'ttlModal',
                rename: 'renameModal',
                addKey: 'addKeyModal',
                addRow: 'addRowModal',
                confirm: 'confirmModal',
                cli: 'showJsonModal'
            }[name]
            if (flag) this[flag] = false
        },
        onSaveValue(key, data) {
            this.updateValue(key, data, 'value')
        },
        onSaveRow(key, data) {
            this.updateValue(key, data, 'updateRowValue')
        },
        onTtlOk(key, data) {
            this.updateValue(key, data, 'ttl')
        },
        onAddRowOk(key, value) {
            this.updateValue(key, value, 'addrow')
        },
        // 桌面端走原生消息通道, 命令由原生侧执行; 浏览器端由终端组件自己发请求
        onCliCommand(data, resolve) {
            setTimeout(() => resolve(''), 300)
        }
    },
    beforeDestroy() {
        if (this.pubsubReconnectTimer) {
            window.clearTimeout(this.pubsubReconnectTimer)
            this.pubsubReconnectTimer = null
        }
        if (window.$websocket) {
            // 组件销毁后不要再触发重连
            window.$websocket.onclose = null
        }
    },
    watch: {
        // 检索词是按 key 独立的, 切 key 时清掉, 否则新 key 一打开就是"空列表"
        currentKey(newKey, oldKey) {
            if (newKey !== oldKey) {
                this.searchKey = ''
                this.currentSelectRowData = {}
            }
        },
        // 切换连接/DB 时重置左侧 key 列表与选中态, 避免残留上一个库的数据
        getTabsKey(newVal, oldVal) {
            if (newVal !== oldVal) {
                this.activeKeyIndex = -1
                this.currentKey = ''
            }
        },
        currentConnectionId() {
            // 换了连接就要在新连接上重新订阅, 否则频道消息会串到上一个连接
            if (this.pubsubSubscribedId !== this.currentConnectionId) {
                this.pubsubSubscribedId = ''
                if (this.currentConnectionId !== '') this.$nextTick(this.ensurePubSubSubscribed)
            }
            if (this.$refs.infoTabs) {
                this.$nextTick(() => {
                    if (this.$refs.infoTabs) this.$refs.infoTabs.$forceUpdate()
                })
            }
        }
    }
}
</script>

<style lang="less">
@import '../theme.less';

.rdm {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: @app-bg;
    color: @ink-700;
    font-size: 13px;
}

.rdm-body {
    display: flex;
    flex: 1;
    min-height: 0;
}
</style>
