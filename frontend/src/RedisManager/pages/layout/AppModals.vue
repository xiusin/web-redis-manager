<template>
    <div>
        <!-- 连接配置 -->
        <Modal :value="connectionVisible" width="440" @input="(val) => $emit('close', 'connection')">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-link" /> 配置 Redis 连接
            </div>
            <Form :model="connection.form" :label-width="72" class="rdm-modal-form">
                <FormItem label="名称">
                    <Input v-model="connection.form.title" placeholder="连接名称"></Input>
                </FormItem>
                <FormItem label="连接方式">
                    <RadioGroup v-model="connection.form.mode">
                        <Radio label="standalone">单机</Radio>
                        <Radio label="sentinel">哨兵</Radio>
                    </RadioGroup>
                </FormItem>
                <template v-if="connection.form.mode === 'sentinel'">
                    <FormItem label="主库名">
                        <Input v-model="connection.form.masterName" placeholder="哨兵 monitor 的 master 名, 如 mymaster"></Input>
                    </FormItem>
                    <FormItem label="哨兵">
                        <Input v-model="connection.form.sentinels" type="textarea" :rows="2"
                               placeholder="10.0.0.1:26379, 10.0.0.2:26379（端口可省略, 默认 26379）"></Input>
                    </FormItem>
                </template>
                <template v-else>
                    <Row :gutter="12">
                        <Col span="15">
                        <FormItem label="地址">
                            <Input v-model="connection.form.ip" placeholder="127.0.0.1">
                            <span slot="prepend">HOST</span>
                            </Input>
                        </FormItem>
                        </Col>
                        <Col span="9">
                        <FormItem label="端口">
                            <Input v-model="connection.form.port" placeholder="6379"></Input>
                        </FormItem>
                        </Col>
                    </Row>
                </template>
                <FormItem label="账号">
                    <Input v-model="connection.form.username" placeholder="可选，Redis &lt; 6.0 不支持"></Input>
                </FormItem>
                <FormItem label="密码">
                    <Input v-model="connection.form.auth" type="password" placeholder="可选，授权密码"></Input>
                </FormItem>
                <FormItem label="访问模式">
                    <Checkbox v-model="connection.form.readonly">只读模式（屏蔽写操作）</Checkbox>
                </FormItem>
            </Form>
            <div slot="footer" class="rdm-modal-footer">
                <Button class="is-left" type="text" :loading="connection.loading" @click="$emit('connection-test')">测试连接</Button>
                <Button @click="close('connection')">取消</Button>
                <Button type="primary" :loading="connection.loading" @click="$emit('connection-save')">保存并连接</Button>
            </div>
        </Modal>

        <!-- 设置 TTL -->
        <Modal :value="ttlVisible" width="400" :loading="ttl.loading" @input="(val) => $emit('close', 'ttl')">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-timer" /> 设置过期时间
            </div>
            <Form :label-width="64" class="rdm-modal-form">
                <FormItem label="KEY">
                    <Input :value="ttl.key" readonly></Input>
                </FormItem>
                <FormItem label="TTL">
                    <Input ref="ttlInput" v-model="ttl.data.ttl" placeholder="-1 表示永不过期，单位秒"></Input>
                </FormItem>
            </Form>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="close('ttl')">取消</Button>
                <Button type="primary" :loading="ttl.loading" @click="onTtlOk">确定</Button>
            </div>
        </Modal>

        <!-- 重命名 -->
        <Modal :value="renameVisible" width="400" @input="(val) => $emit('close', 'rename')">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-create" /> 重命名 KEY
            </div>
            <Form :label-width="80" class="rdm-modal-form">
                <FormItem label="当前名称">
                    <Input v-model="rename.old" readonly></Input>
                </FormItem>
                <FormItem label="新名称">
                    <Input ref="renameNew" v-model="rename.new" placeholder="请输入新的 key 名称"></Input>
                </FormItem>
            </Form>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="close('rename')">取消</Button>
                <Button type="primary" :loading="rename.loading" @click="onRenameOk">确定</Button>
            </div>
        </Modal>

        <!-- 新增 key -->
        <Modal :value="addKeyVisible" width="620" @input="(val) => $emit('close', 'addKey')">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-add-circle" /> 新增 KEY
            </div>
            <Form :label-width="70" class="rdm-modal-form">
                <FormItem label="KEY">
                    <Input ref="addKeyName" v-model="addKey.value.key" placeholder="请输入 key 名称"></Input>
                </FormItem>
                <FormItem label="类型">
                    <RadioGroup v-model="addKey.type" type="button" size="small" class="rdm-type-picker">
                        <Radio label="string"><span class="rdm-type-dot is-string"></span><span>string</span></Radio>
                        <Radio label="list"><span class="rdm-type-dot is-list"></span><span>list</span></Radio>
                        <Radio label="set"><span class="rdm-type-dot is-set"></span><span>set</span></Radio>
                        <Radio label="zset"><span class="rdm-type-dot is-zset"></span><span>zset</span></Radio>
                        <Radio label="hash"><span class="rdm-type-dot is-hash"></span><span>hash</span></Radio>
                        <Radio label="stream"><span class="rdm-type-dot is-stream"></span><span>stream</span></Radio>
                        <Radio label="JSON" disabled><span class="rdm-type-dot"></span><span>JSON</span></Radio>
                        <Radio label="RediSearch" disabled><span class="rdm-type-dot"></span><span>RediSearch</span></Radio>
                    </RadioGroup>
                </FormItem>
                <FormItem label="SCORE" v-if="addKey.type === 'zset'">
                    <Input ref="addKeyRowKey" v-model="addKey.value.keyorscore" placeholder="分值"></Input>
                </FormItem>
                <FormItem label="HASH KEY" v-if="addKey.type === 'hash'">
                    <Input ref="addKeyRowKey" v-model="addKey.value.keyorscore" placeholder="field"></Input>
                </FormItem>
                <FormItem label="ID" v-if="addKey.type === 'stream'">
                    <Input ref="addKeyRowKey" v-model="addKey.value.keyorscore" placeholder="*(自动生成)"></Input>
                </FormItem>
                <FormItem label="VALUE">
                    <Input ref="addKeyValue" v-model="addKey.value.data" type="textarea" :autosize="{ minRows: 6, maxRows: 6 }"></Input>
                </FormItem>
            </Form>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="close('addKey')">取消</Button>
                <Button type="primary" :loading="addKey.loading" @click="onAddKeyOk">创建</Button>
            </div>
        </Modal>

        <!-- 插入一行 -->
        <Modal :value="addRowVisible" width="440" @input="(val) => $emit('close', 'addRow')">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-add" /> 插入一行
                <small>{{ addRow.value.key }}</small>
            </div>
            <div class="rdm-modal-form">
                <Input ref="rowKey" v-model="addRow.value.newRowKey" style="margin-bottom: 8px" v-if="addRow.data.type === 'hash'"
                    placeholder="请输入新 key"></Input>
                <Input ref="rowKey" v-model="addRow.value.newRowKey" style="margin-bottom: 8px" v-if="addRow.data.type === 'zset'"
                    placeholder="请输入分值"></Input>
                <Input ref="rowKey" v-model="addRow.value.newRowKey" style="margin-bottom: 8px" v-if="addRow.data.type === 'stream'"
                    placeholder="请输入新 ID：*(自动生成)"></Input>
                <Input ref="rowValue" v-model="addRow.value.newRowValue" type="textarea" :autosize="{ minRows: 4, maxRows: 8 }"
                    placeholder="请输入数据"></Input>
            </div>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="close('addRow')">取消</Button>
                <Button type="primary" :loading="addRow.loading" @click.native="onAddRowOk">确定</Button>
            </div>
        </Modal>

        <!-- 危险操作确认 -->
        <Modal :value="confirmVisible" width="400" @input="(val) => $emit('close', 'confirm')">
            <div slot="header" class="rdm-modal-title is-danger">
                <Icon type="md-alert" /> 操作确认
            </div>
            <p class="rdm-confirm-text">{{ confirm.text }}</p>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="close('confirm')">取消</Button>
                <Button type="error" @click="$emit('confirm-ok')">确定</Button>
            </div>
        </Modal>

        <!-- 移动 key 到其它 DB -->
        <Modal :value="moveVisible" :loading="move.loading" @input="(val) => $emit('close', 'move')">
            <div slot="header" class="rdm-modal-title">
                <Icon type="md-swap" /> 移动 KEY 到其它 DB
            </div>
            <div class="rdm-move-body">
                <Form :label-width="50" class="rdm-modal-form">
                    <FormItem label="DB">
                        <Select v-model="move.db" placeholder="选择目标 DB">
                            <Option v-for="index in dbCount" :key="index - 1" :value="index - 1"
                                :disabled="index - 1 == currentDb">
                                DB({{ index - 1 }})
                            </Option>
                        </Select>
                    </FormItem>
                </Form>
            </div>
            <div slot="footer" class="rdm-modal-footer">
                <Button @click="close('move')">取消</Button>
                <Button type="primary" :loading="move.loading" @click="$emit('move-ok')">确定</Button>
            </div>
        </Modal>

        <!-- 命令行 -->
        <Modal class="showJsonModal" :value="cliVisible" fullscreen footer-hide @input="(val) => $emit('close', 'cli')">
            <div slot="header" class="rdm-cli-head">
                <Icon type="md-terminal" />
                <span class="title">redis-cli</span>
                <span class="db">DB {{ cli.dbIndex >= 0 ? cli.dbIndex : 0 }}</span>
            </div>
            <VueTerminal v-if="cliVisible" :id="cli.connectionId" :index="cli.dbIndex" console-sign="redis-cli $"
                style="height: 100%; font-size:14px;" @command="(data, resolve) => $emit('command', data, resolve)"></VueTerminal>
        </Modal>
    </div>
</template>

<script>
import VueTerminal from '../../../vue-terminal-ui'

export default {
    name: 'AppModals',
    components: { VueTerminal },
    props: {
        connection: { type: Object, required: true },
        ttl: { type: Object, required: true },
        rename: { type: Object, required: true },
        addKey: { type: Object, required: true },
        addRow: { type: Object, required: true },
        confirm: { type: Object, required: true },
        move: { type: Object, required: true },
        cli: { type: Object, required: true },
        connectionVisible: { type: Boolean, default: false },
        ttlVisible: { type: Boolean, default: false },
        renameVisible: { type: Boolean, default: false },
        addKeyVisible: { type: Boolean, default: false },
        addRowVisible: { type: Boolean, default: false },
        confirmVisible: { type: Boolean, default: false },
        moveVisible: { type: Boolean, default: false },
        cliVisible: { type: Boolean, default: false },
        dbCount: { type: Number, default: 0 },
        currentDb: { type: Number, default: -1 }
    },
    methods: {
        // Modal 的内容会被克隆到 transfer 节点, 插槽里的 v-model 不一定同步回 prop,
        // 提交时以实际输入框的值兜底, 避免"填了却提交空值"
        currentValue(refName, fallback) {
            const input = this.$refs[refName]
            if (input && input.currentValue !== undefined && input.currentValue !== null) return input.currentValue
            return fallback
        },
        onTtlOk() {
            const data = Object.assign({}, this.ttl.data)
            data.ttl = this.currentValue('ttlInput', data.ttl)
            this.$emit('ttl-ok', this.ttl.key, data)
        },
        onRenameOk() {
            const value = Object.assign({}, this.rename)
            value.new = this.currentValue('renameNew', value.new)
            this.$emit('rename-ok', value)
        },
        onAddKeyOk() {
            const value = Object.assign({}, this.addKey.value)
            value.key = this.currentValue('addKeyName', value.key)
            value.keyorscore = this.currentValue('addKeyRowKey', value.keyorscore)
            value.data = this.currentValue('addKeyValue', value.data)
            this.$emit('add-key-ok', value, this.addKey.type)
        },
        onAddRowOk() {
            const keyInput = this.$refs.rowKey
            const valueInput = this.$refs.rowValue
            const row = Object.assign({}, this.addRow.value)
            if (keyInput && keyInput.currentValue !== undefined) row.newRowKey = keyInput.currentValue
            if (valueInput && valueInput.currentValue !== undefined) row.newRowValue = valueInput.currentValue
            this.$emit('add-row-ok', row.key, row)
        },
        close(name) {
            this.$emit('close', name)
        }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './AppModals.vue.style';
</style>
