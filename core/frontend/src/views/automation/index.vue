<template>
	<div class="p-24px">
		<n-tabs v-model:value="tab" type="line" animated>
			<n-tab-pane name="flows" :tab="$t('automation.tabs.flows')">
				<flow-table />
			</n-tab-pane>
			<n-tab-pane name="webhooks" :tab="$t('automation.tabs.webhooks')">
				<webhook-table />
			</n-tab-pane>
		</n-tabs>
	</div>
</template>

<script lang="ts" setup>
import FlowTable from './components/FlowTable.vue'
import WebhookTable from './components/WebhookTable.vue'

const tab = ref('flows')
</script>
