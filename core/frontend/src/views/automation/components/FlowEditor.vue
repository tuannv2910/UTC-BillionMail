<template>
	<n-modal
		v-model:show="show"
		preset="card"
		class="max-w-860px"
		:title="form.id ? $t('automation.flow.edit') : $t('automation.flow.add')"
		:mask-closable="false">
		<n-form label-placement="top">
			<n-form-item :label="$t('automation.flow.name')">
				<n-input v-model:value="form.name" :maxlength="128" />
			</n-form-item>

			<n-grid :cols="2" :x-gap="12">
				<n-gi>
					<n-form-item :label="$t('automation.flow.trigger')">
						<n-select v-model:value="form.trigger_type" :options="triggerOptions" />
					</n-form-item>
				</n-gi>
				<n-gi>
					<n-form-item v-if="form.trigger_type === 'contact_added'" :label="$t('automation.flow.group')">
						<n-select v-model:value="form.trigger_group_id" filterable :options="opts.groups" />
					</n-form-item>
					<n-form-item v-else-if="form.trigger_type === 'tag_added'" :label="$t('automation.flow.tag')">
						<n-select v-model:value="form.trigger_tag_id" filterable :options="opts.tags" />
					</n-form-item>
					<n-form-item v-else :label="$t('automation.flow.campaign')">
						<n-select v-model:value="form.trigger_task_id" filterable :options="opts.tasks" />
					</n-form-item>
				</n-gi>
			</n-grid>

			<div class="text-14px font-600 mb-8px">{{ $t('automation.flow.steps') }}</div>
			<div v-for="(step, i) in form.steps" :key="i" class="flow-step">
				<div class="flex items-center justify-between mb-8px">
					<n-tag :type="step.type === 'wait' ? 'default' : 'primary'" size="small" :bordered="false">
						{{ i + 1 }}. {{ step.type === 'wait' ? $t('automation.step.wait') : $t('automation.step.send') }}
					</n-tag>
					<n-flex :size="4">
						<n-button size="tiny" quaternary :disabled="i === 0" @click="move(i, -1)">↑</n-button>
						<n-button size="tiny" quaternary :disabled="i === form.steps.length - 1" @click="move(i, 1)">
							↓
						</n-button>
						<n-button size="tiny" quaternary type="error" @click="form.steps.splice(i, 1)">
							{{ $t('common.actions.delete') }}
						</n-button>
					</n-flex>
				</div>

				<n-flex v-if="step.type === 'wait'" align="center">
					<n-input-number
						:value="waitValue(step)"
						:min="1"
						class="w-160px"
						@update:value="v => setWait(step, v, waitUnit(step))" />
					<n-select
						:value="waitUnit(step)"
						class="w-140px"
						:options="unitOptions"
						@update:value="u => setWait(step, waitValue(step), u)" />
				</n-flex>

				<n-grid v-else :cols="2" :x-gap="12">
					<n-gi>
						<n-form-item :label="$t('automation.step.template')" :show-feedback="false" class="mb-8px">
							<n-select v-model:value="step.template_id" filterable :options="opts.templates" />
						</n-form-item>
					</n-gi>
					<n-gi>
						<n-form-item :label="$t('automation.step.subject')" :show-feedback="false" class="mb-8px">
							<n-input v-model:value="step.subject" />
						</n-form-item>
					</n-gi>
					<n-gi>
						<n-form-item :label="$t('automation.step.sender')" :show-feedback="false" class="mb-8px">
							<n-select v-model:value="step.addresser" filterable :options="opts.senders" />
						</n-form-item>
					</n-gi>
					<n-gi>
						<n-form-item :label="$t('automation.step.fullName')" :show-feedback="false" class="mb-8px">
							<n-input v-model:value="step.full_name" />
						</n-form-item>
					</n-gi>
					<n-gi :span="2">
						<n-form-item :label="$t('automation.step.condition')" :show-feedback="false">
							<n-select v-model:value="step.condition" :options="conditionOptions(i)" />
						</n-form-item>
					</n-gi>
				</n-grid>
			</div>

			<n-flex class="mt-8px">
				<n-button dashed @click="addStep('send')">+ {{ $t('automation.step.send') }}</n-button>
				<n-button dashed @click="addStep('wait')">+ {{ $t('automation.step.wait') }}</n-button>
			</n-flex>
			<div class="text-12px text-desc mt-12px">{{ $t('automation.flow.help') }}</div>
		</n-form>

		<template #footer>
			<n-flex justify="end">
				<n-button @click="show = false">{{ $t('common.actions.cancel') }}</n-button>
				<n-button type="primary" :loading="saving" @click="handleSave">{{ $t('common.actions.save') }}</n-button>
			</n-flex>
		</template>
	</n-modal>
</template>

<script lang="ts" setup>
import { SelectOption } from 'naive-ui'
import { isArray } from '@/utils'
import { getGroupAll } from '@/api/modules/contacts/group'
import { getTagAll } from '@/views/contacts/tags/service'
import { getTemplateAll } from '@/api/modules/market/template'
import { getTaskList } from '@/api/modules/market/task'
import { getMailboxList } from '@/api/modules/mailbox'
import { saveFlow, type Flow, type FlowStep } from '@/api/modules/automation'

const emit = defineEmits<{ saved: [] }>()
const { t } = useI18n()

const show = ref(false)
const saving = ref(false)

const blankForm = () => ({
	id: 0,
	name: '',
	trigger_type: 'contact_added' as Flow['trigger_type'],
	trigger_group_id: null as number | null,
	trigger_tag_id: null as number | null,
	trigger_task_id: null as number | null,
	steps: [] as FlowStep[],
})

const form = reactive(blankForm())

const opts = reactive({
	groups: [] as SelectOption[],
	tags: [] as SelectOption[],
	templates: [] as SelectOption[],
	tasks: [] as SelectOption[],
	senders: [] as SelectOption[],
})

let optionsLoaded = false
const loadOptions = async () => {
	if (optionsLoaded) return
	optionsLoaded = true
	const [groups, tags, templates, tasks, mailboxes] = await Promise.allSettled([
		getGroupAll(),
		getTagAll({}),
		getTemplateAll(),
		getTaskList({ page: 1, page_size: 200, keyword: '' } as never),
		getMailboxList({ page: 1, page_size: 1000, domain: '' }),
	])
	const val = <T,>(r: PromiseSettledResult<unknown>) => (r.status === 'fulfilled' ? (r.value as T) : undefined)
	opts.groups = (val<{ list: { id: number; name: string }[] }>(groups)?.list || []).map(g => ({
		label: g.name,
		value: g.id,
	}))
	opts.tags = (val<{ list: { id: number; name: string }[] }>(tags)?.list || []).map(g => ({
		label: g.name,
		value: g.id,
	}))
	const tpl = val<{ id: number; temp_name: string }[]>(templates)
	opts.templates = (isArray(tpl) ? tpl : []).map(g => ({ label: g.temp_name, value: g.id }))
	opts.tasks = (val<{ list: { id: number; task_name: string; subject: string }[] }>(tasks)?.list || []).map(g => ({
		label: g.task_name || g.subject,
		value: g.id,
	}))
	opts.senders = (val<{ list: { username: string }[] }>(mailboxes)?.list || []).map(g => ({
		label: g.username,
		value: g.username,
	}))
}

const triggerOptions = computed(() =>
	(['contact_added', 'tag_added', 'opened', 'clicked'] as const).map(v => ({
		label: t(`automation.trigger.${v}`),
		value: v,
	}))
)

const unitOptions = computed(() => [
	{ label: t('automation.unit.minutes'), value: 1 },
	{ label: t('automation.unit.hours'), value: 60 },
	{ label: t('automation.unit.days'), value: 1440 },
])

const waitUnit = (s: FlowStep) => {
	const m = s.wait_minutes || 0
	if (m > 0 && m % 1440 === 0) return 1440
	if (m > 0 && m % 60 === 0) return 60
	return 1
}
const waitValue = (s: FlowStep) => Math.max(1, Math.round((s.wait_minutes || 0) / waitUnit(s)))
const setWait = (s: FlowStep, value: number | null, unit: number) => {
	s.wait_minutes = Math.max(1, value || 1) * unit
}

const conditionOptions = (index: number) => {
	const hasEarlierSend = form.steps.slice(0, index).some(s => s.type === 'send')
	return (['', 'opened', 'not_opened', 'clicked', 'not_clicked'] as const).map(v => ({
		label: t(`automation.condition.${v || 'none'}`),
		value: v,
		disabled: v !== '' && !hasEarlierSend,
	}))
}

const addStep = (type: FlowStep['type']) => {
	if (type === 'wait') {
		form.steps.push({ type, wait_minutes: 1440 })
		return
	}
	const prev = [...form.steps].reverse().find(s => s.type === 'send')
	form.steps.push({
		type,
		template_id: null,
		subject: '',
		addresser: prev?.addresser || null,
		full_name: prev?.full_name || '',
		condition: '',
	})
}

const move = (i: number, d: number) => {
	const [s] = form.steps.splice(i, 1)
	form.steps.splice(i + d, 0, s)
}

const open = (flow?: Flow | null) => {
	Object.assign(form, blankForm())
	if (flow) {
		Object.assign(form, {
			id: flow.id,
			name: flow.name,
			trigger_type: flow.trigger_type,
			trigger_group_id: flow.trigger_group_id || null,
			trigger_tag_id: flow.trigger_tag_id || null,
			trigger_task_id: flow.trigger_task_id || null,
			steps: JSON.parse(JSON.stringify(flow.steps || [])),
		})
	} else {
		addStep('send')
	}
	show.value = true
	loadOptions()
}

const handleSave = async () => {
	saving.value = true
	try {
		await saveFlow({
			id: form.id,
			name: form.name,
			trigger_type: form.trigger_type,
			trigger_group_id: form.trigger_group_id || 0,
			trigger_tag_id: form.trigger_tag_id || 0,
			trigger_task_id: form.trigger_task_id || 0,
			steps: form.steps.map(s => ({ ...s, template_id: s.template_id || 0, addresser: s.addresser || '' })),
		})
		show.value = false
		emit('saved')
	} finally {
		saving.value = false
	}
}

defineExpose({ open })
</script>

<style lang="scss" scoped>
.flow-step {
	border: 1px solid var(--color-border-1, #e5e7eb);
	border-radius: 8px;
	padding: 12px;
	margin-bottom: 10px;
}
</style>
