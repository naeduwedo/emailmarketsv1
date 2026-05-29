<template>
  <main class="marketing-page">
    <section class="workspace">
      <div class="heading">
        <div>
          <p class="eyebrow">Email Marketing</p>
          <h1>邮件营销工作台</h1>
          <p>从公开线索研究、合规确认、活动发送到反馈统计，集中完成营销闭环。</p>
        </div>
        <button class="primary-action" :disabled="loading" @click="refreshAll">刷新数据</button>
      </div>

      <div v-if="notice" class="notice" :class="noticeType">{{ notice }}</div>

      <div class="metrics">
        <div>
          <span>线索总数</span>
          <strong>{{ totalLeads }}</strong>
        </div>
        <div>
          <span>可发送</span>
          <strong>{{ optedInCount }}</strong>
        </div>
        <div>
          <span>活动数</span>
          <strong>{{ campaigns.length }}</strong>
        </div>
        <div>
          <span>最近发送</span>
          <strong>{{ lastSendResult }}</strong>
        </div>
      </div>

      <div class="grid">
        <section class="panel">
          <div class="panel-title">
            <h2>线索发现</h2>
            <span>公开页面提取的邮箱默认不可群发</span>
          </div>
          <textarea v-model="seedUrlText" rows="5" placeholder="每行一个公开网页 URL，例如 https://example.com/contact"></textarea>
          <div class="form-row">
            <input v-model="discoverTags" placeholder="标签，例如 SaaS, 北美" />
            <input v-model.number="discoverLimit" type="number" min="1" max="200" />
          </div>
          <button :disabled="loading" @click="discover">发现邮箱线索</button>
          <div v-if="discoveryRunning || discoveryProgress > 0" class="discovery-progress">
            <div class="progress-head">
              <span>{{ discoveryStatusText }}</span>
              <strong>{{ discoveryProgress }}%</strong>
            </div>
            <div class="progress-track">
              <div class="progress-bar" :style="{ width: `${discoveryProgress}%` }"></div>
            </div>
            <div class="progress-meta">
              <span>已扫描 {{ discoveryPagesScanned }} / {{ discoveryMaxPages }} 页</span>
              <span>已发现 {{ discoveryFoundCount }} 个邮箱</span>
              <span>并发线程 {{ discoveryWorkerCount }}</span>
            </div>
            <p v-if="discoveryCurrentURL" class="progress-url">{{ discoveryCurrentURL }}</p>
            <a v-if="discoveryCSVURL" class="csv-link" :href="discoveryCSVURL" target="_blank">下载去重清洗后的 CSV</a>
          </div>
        </section>

        <section class="panel">
          <div class="panel-title">
            <h2>导入许可名单</h2>
            <span>适合展会、表单、CRM 中已获许可的客户</span>
          </div>
          <textarea v-model="importText" rows="5" placeholder="email,name,company,tags&#10;ada@example.com,Ada,Example Inc,SaaS"></textarea>
          <button :disabled="loading" @click="importOptInLeads">导入为可发送</button>
        </section>
      </div>

      <section class="panel">
        <div class="panel-title row">
          <div>
            <h2>线索池</h2>
            <span>只有“可发送”的线索会进入群发任务</span>
          </div>
          <div class="filters">
            <select v-model="leadStatus" @change="loadLeads">
              <option value="">全部状态</option>
              <option value="unknown">待确认</option>
              <option value="opted_in">可发送</option>
              <option value="unsubscribed">已退订</option>
              <option value="bounced">退信</option>
            </select>
            <input v-model="leadQuery" placeholder="搜索邮箱/姓名/公司" @keyup.enter="loadLeads" />
          </div>
        </div>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>邮箱</th>
                <th>姓名/公司</th>
                <th>来源</th>
                <th>标签</th>
                <th>评分</th>
                <th>状态</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="lead in leads" :key="lead.id">
                <td>{{ lead.email }}</td>
                <td>{{ lead.name || '-' }}<small>{{ lead.company }}</small></td>
                <td><a v-if="lead.source_url" :href="lead.source_url" target="_blank">{{ lead.source }}</a><span v-else>{{ lead.source }}</span></td>
                <td>{{ lead.tags || '-' }}</td>
                <td>{{ lead.quality_score }}</td>
                <td>
                  <select :value="lead.consent_status" @change="changeConsent(lead.email, ($event.target as HTMLSelectElement).value)">
                    <option value="unknown">待确认</option>
                    <option value="opted_in">可发送</option>
                    <option value="unsubscribed">已退订</option>
                    <option value="bounced">退信</option>
                  </select>
                </td>
              </tr>
              <tr v-if="!leads.length">
                <td colspan="6" class="empty">暂无线索</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <div class="grid campaign-grid">
        <section class="panel">
          <div class="panel-title">
            <h2>创建营销活动</h2>
            <span v-pre>支持变量 {{name}}、{{email}}、{{company}}</span>
          </div>
          <input v-model="campaignForm.name" placeholder="活动名称" />
          <input v-model="campaignForm.subject" placeholder="邮件标题" />
          <input v-model="campaignForm.preview_text" placeholder="预览摘要" />
          <input v-model="campaignForm.target_tags" placeholder="目标标签，多个用逗号分隔" />
          <textarea v-model="campaignForm.body_text" rows="7" placeholder="纯文本内容，系统会自动追加退订链接"></textarea>
          <textarea v-model="campaignForm.body_html" rows="7" placeholder="HTML 内容，可选"></textarea>
          <button :disabled="loading" @click="createCampaign">保存活动</button>
        </section>

        <section class="panel">
          <div class="panel-title">
            <h2>活动列表</h2>
            <span>发送会自动过滤未许可和退订邮箱</span>
          </div>
          <div class="campaign-list">
            <article v-for="campaign in campaigns" :key="campaign.id">
              <div>
                <strong>{{ campaign.name }}</strong>
                <span>{{ campaign.subject }}</span>
              </div>
              <div class="campaign-actions">
                <button :disabled="loading" @click="sendCampaign(campaign.id)">发送</button>
                <button :disabled="loading" @click="loadStats(campaign.id)">统计</button>
              </div>
            </article>
            <p v-if="!campaigns.length" class="empty">暂无活动</p>
          </div>
          <pre v-if="selectedStats">{{ selectedStats }}</pre>
        </section>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { emailMarketingService, type LeadDiscoveryProgress, type MarketingCampaign, type MarketingLead } from '@/api/cms'
import { API_PUBLIC_ORIGIN } from '@/config/api'

const loading = ref(false)
const notice = ref('')
const noticeType = ref<'ok' | 'error'>('ok')
const leads = ref<MarketingLead[]>([])
const campaigns = ref<MarketingCampaign[]>([])
const totalLeads = ref(0)
const leadStatus = ref('')
const leadQuery = ref('')
const seedUrlText = ref('')
const discoverTags = ref('web-research')
const discoverLimit = ref(50)
const discoveryRunning = ref(false)
const discoveryProgress = ref(0)
const discoveryPagesScanned = ref(0)
const discoveryMaxPages = ref(60)
const discoveryFoundCount = ref(0)
const discoveryWorkerCount = ref(0)
const discoveryCurrentURL = ref('')
const discoveryCSVURL = ref('')
const discoveryStatusText = ref('准备搜索')
const importText = ref('')
const lastSendResult = ref('-')
const selectedStats = ref('')
const apiBaseURL = API_PUBLIC_ORIGIN

const campaignForm = reactive({
  name: '',
  subject: '',
  preview_text: '',
  target_tags: '',
  body_text: '你好 {{name}}，\n\n我们注意到 {{company}} 可能会关注提升销售转化效率。欢迎回复这封邮件，我们可以提供一份简短方案。\n\n祝好',
  body_html: ''
})

const optedInCount = computed(() => leads.value.filter((lead) => lead.consent_status === 'opted_in').length)

const showNotice = (message: string, type: 'ok' | 'error' = 'ok') => {
  notice.value = message
  noticeType.value = type
}

const withLoading = async (task: () => Promise<void>) => {
  loading.value = true
  try {
    await task()
  } catch (error: any) {
    showNotice(error?.response?.data?.error || error?.message || '操作失败', 'error')
  } finally {
    loading.value = false
  }
}

const loadLeads = () => withLoading(async () => {
  const response: any = await emailMarketingService.listLeads({ status: leadStatus.value, q: leadQuery.value, page: 1, page_size: 50 })
  leads.value = response.data.leads || []
  totalLeads.value = response.data.total || 0
})

const loadCampaigns = async () => {
  const response: any = await emailMarketingService.listCampaigns()
  campaigns.value = response.data || []
}

const refreshAll = () => withLoading(async () => {
  await Promise.all([loadLeads(), loadCampaigns()])
  showNotice('数据已刷新')
})

const wait = (ms: number) => new Promise((resolve) => window.setTimeout(resolve, ms))

const applyDiscoveryProgress = (progress: LeadDiscoveryProgress) => {
  discoveryProgress.value = Math.max(discoveryProgress.value, progress.progress || 0)
  discoveryPagesScanned.value = progress.pages_scanned || 0
  discoveryMaxPages.value = progress.max_pages || 60
  discoveryFoundCount.value = progress.found_count || 0
  discoveryWorkerCount.value = progress.worker_count || 0
  discoveryCurrentURL.value = progress.current_url || ''
  discoveryCSVURL.value = progress.csv_url || discoveryCSVURL.value
  if (progress.status === 'completed') {
    discoveryProgress.value = 100
    discoveryStatusText.value = '搜索完成'
  } else if (progress.status === 'failed') {
    discoveryStatusText.value = '搜索失败'
  } else {
    discoveryStatusText.value = '正在搜索邮箱线索'
  }
}

const discover = () => withLoading(async () => {
  const seed_urls = seedUrlText.value.split('\n').map((line) => line.trim()).filter(Boolean)
  if (!seed_urls.length) {
    showNotice('请先输入至少一个公开网页 URL', 'error')
    return
  }
  discoveryRunning.value = true
  discoveryProgress.value = 1
  discoveryPagesScanned.value = 0
  discoveryFoundCount.value = 0
  discoveryCurrentURL.value = ''
  discoveryCSVURL.value = ''
  discoveryStatusText.value = '正在启动搜索任务'
  try {
    const started: any = await emailMarketingService.startLeadDiscovery({ seed_urls, tags: discoverTags.value, limit: discoverLimit.value })
    const jobId = started.data.job_id
    applyDiscoveryProgress(started.data.progress)

    let finalProgress: LeadDiscoveryProgress | null = null
    for (;;) {
      await wait(1000)
      const response: any = await emailMarketingService.leadDiscoveryStatus(jobId)
      const progress = response.data as LeadDiscoveryProgress
      applyDiscoveryProgress(progress)
      if (progress.status === 'completed' || progress.status === 'failed') {
        finalProgress = progress
        break
      }
    }
    if (finalProgress?.status === 'failed') {
      throw new Error(finalProgress.error || '搜索任务失败')
    }
    showNotice(`发现并保存 ${finalProgress?.found_count || 0} 条线索，状态为待确认`)
    await loadLeads()
  } finally {
    discoveryRunning.value = false
  }
})

const importOptInLeads = () => withLoading(async () => {
  const rows = importText.value.split('\n').map((line) => line.trim()).filter(Boolean)
  const leadsToImport = rows.map((row) => {
    const [email, name = '', company = '', tags = ''] = row.split(',').map((item) => item.trim())
    return { email, name, company, tags, source: 'opt_in_import', consent_status: 'opted_in' }
  })
  const response: any = await emailMarketingService.importLeads(leadsToImport)
  showNotice(`导入 ${response.data.length} 条可发送线索`)
  importText.value = ''
  await loadLeads()
})

const changeConsent = (email: string, status: string) => withLoading(async () => {
  await emailMarketingService.updateConsent(email, status)
  showNotice(`${email} 状态已更新`)
  await loadLeads()
})

const createCampaign = () => withLoading(async () => {
  await emailMarketingService.createCampaign(campaignForm)
  showNotice('活动已创建')
  campaignForm.name = ''
  campaignForm.subject = ''
  await loadCampaigns()
})

const sendCampaign = (id: number) => withLoading(async () => {
  const response: any = await emailMarketingService.sendCampaign(id, { base_url: apiBaseURL, limit: 500 })
  const data = response.data
  lastSendResult.value = `${data.sent}/${data.total}`
  showNotice(`发送完成：成功 ${data.sent}，失败 ${data.failed}`)
})

const loadStats = (id: number) => withLoading(async () => {
  const response: any = await emailMarketingService.campaignStats(id)
  selectedStats.value = JSON.stringify(response.data, null, 2)
})

onMounted(refreshAll)
</script>

<style scoped>
.marketing-page {
  min-height: 100vh;
  background: #f6f8fb;
  padding: 104px 20px 48px;
}

.workspace {
  max-width: 1180px;
  margin: 0 auto;
}

.heading,
.metrics,
.grid,
.panel-title.row,
.form-row,
.filters,
.campaign-actions {
  display: flex;
  gap: 16px;
}

.heading {
  align-items: flex-end;
  justify-content: space-between;
  margin-bottom: 24px;
}

.eyebrow {
  color: #0f766e;
  font-weight: 700;
  letter-spacing: 0;
  margin-bottom: 8px;
}

h1 {
  color: #172033;
  font-size: 2.4rem;
  line-height: 1.15;
  margin-bottom: 10px;
}

h2 {
  color: #172033;
  font-size: 1.1rem;
}

.heading p,
.panel-title span,
small {
  color: #667085;
}

.metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  margin-bottom: 20px;
}

.metrics div,
.panel {
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.05);
}

.metrics div {
  padding: 18px;
}

.metrics span {
  color: #667085;
  display: block;
  margin-bottom: 6px;
}

.metrics strong {
  color: #172033;
  font-size: 1.8rem;
}

.grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  margin-bottom: 20px;
}

.panel {
  padding: 20px;
  margin-bottom: 20px;
}

.panel-title {
  margin-bottom: 16px;
}

.panel-title.row {
  justify-content: space-between;
  align-items: center;
}

input,
textarea,
select {
  width: 100%;
  border: 1px solid #d0d5dd;
  border-radius: 8px;
  padding: 11px 12px;
  font: inherit;
  color: #172033;
  background: white;
  margin-bottom: 12px;
}

textarea {
  resize: vertical;
}

button,
.primary-action {
  border: 0;
  border-radius: 8px;
  background: #0f766e;
  color: white;
  cursor: pointer;
  font-weight: 700;
  padding: 11px 16px;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.notice {
  border-radius: 8px;
  padding: 12px 14px;
  margin-bottom: 18px;
}

.notice.ok {
  background: #ecfdf3;
  color: #067647;
}

.notice.error {
  background: #fef3f2;
  color: #b42318;
}

.discovery-progress {
  border: 1px solid #d0d5dd;
  border-radius: 8px;
  margin-top: 14px;
  padding: 14px;
}

.progress-head,
.progress-meta {
  display: flex;
  justify-content: space-between;
  gap: 12px;
}

.progress-head {
  align-items: center;
  color: #172033;
  font-weight: 700;
  margin-bottom: 10px;
}

.progress-track {
  background: #eef2f6;
  border-radius: 999px;
  height: 10px;
  overflow: hidden;
}

.progress-bar {
  background: #0f766e;
  border-radius: inherit;
  height: 100%;
  transition: width 0.25s ease;
}

.progress-meta {
  color: #667085;
  flex-wrap: wrap;
  font-size: 0.9rem;
  margin-top: 10px;
}

.progress-url {
  color: #475467;
  font-size: 0.85rem;
  margin-top: 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.csv-link {
  color: #0f766e;
  display: inline-flex;
  font-weight: 700;
  margin-top: 10px;
}

.table-wrap {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th,
td {
  border-bottom: 1px solid #eef0f3;
  padding: 12px;
  text-align: left;
  vertical-align: top;
}

th {
  color: #475467;
  font-size: 0.9rem;
}

td small {
  display: block;
  margin-top: 4px;
}

.campaign-list {
  display: grid;
  gap: 12px;
}

.campaign-list article {
  border: 1px solid #eef0f3;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 14px;
}

.campaign-list span {
  color: #667085;
  display: block;
  margin-top: 4px;
}

.empty {
  color: #98a2b3;
  text-align: center;
}

pre {
  background: #172033;
  color: #e7edf8;
  border-radius: 8px;
  overflow: auto;
  padding: 14px;
  margin-top: 16px;
}

@media (max-width: 860px) {
  .heading,
  .panel-title.row,
  .campaign-list article {
    align-items: stretch;
    flex-direction: column;
  }

  .metrics,
  .grid {
    grid-template-columns: 1fr;
  }

  h1 {
    font-size: 2rem;
  }
}
</style>
