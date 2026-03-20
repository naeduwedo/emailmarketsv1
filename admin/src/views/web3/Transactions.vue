<template>
  <div class="transactions-container">
    <div class="page-header">
      <h2>Web3 交易记录</h2>
      <el-button type="primary" @click="refreshTransactions" :loading="loading">
        <el-icon><Refresh /></el-icon> 刷新
      </el-button>
    </div>

    <!-- Filters -->
    <el-card class="filters-card" shadow="hover">
      <el-form :inline="true" class="filters-form">
        <el-form-item label="区块链">
          <el-select v-model="selectedChain" placeholder="选择链" style="width: 150px;" @change="loadTransactions">
            <el-option
              v-for="chain in chains"
              :key="chain.id"
              :label="chain.name"
              :value="chain.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="交易哈希">
          <el-input
            v-model="txHash"
            placeholder="输入交易哈希"
            style="width: 350px;"
            clearable
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="queryTransaction" :loading="loading">
            查询
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- Transaction Detail -->
    <el-card v-if="transactionDetail" class="detail-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span>交易详情</span>
          <el-tag :type="transactionDetail.status === 'confirmed' ? 'success' : 'warning'">
            {{ transactionDetail.status === 'confirmed' ? '已确认' : '确认中' }}
          </el-tag>
        </div>
      </template>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="交易哈希">
          <span class="hash-text">{{ transactionDetail.hash }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="区块高度">
          {{ transactionDetail.block_number || 'Pending' }}
        </el-descriptions-item>
        <el-descriptions-item label="From">
          <span class="address-text">{{ transactionDetail.from }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="To">
          <span class="address-text">{{ transactionDetail.to }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="金额">
          {{ transactionDetail.amount }} {{ transactionDetail.symbol || '' }}
        </el-descriptions-item>
        <el-descriptions-item label="Gas Fee">
          {{ transactionDetail.gas_fee || 'N/A' }}
        </el-descriptions-item>
        <el-descriptions-item label="时间">
          {{ formatTime(transactionDetail.time) }}
        </el-descriptions-item>
        <el-descriptions-item label="确认数">
          {{ transactionDetail.confirmations || 0 }}
        </el-descriptions-item>
      </el-descriptions>
      <div class="tx-actions">
        <el-button type="primary" size="small" @click="openInExplorer">
          在浏览器中查看
        </el-button>
      </div>
    </el-card>

    <!-- Recent Transactions List -->
    <el-card class="transactions-list-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span>交易列表</span>
        </div>
      </template>
      <el-table :data="transactions" v-loading="loading" stripe>
        <el-table-column prop="hash" label="交易哈希" width="220">
          <template #default="scope">
            <a
              href="javascript:void(0)"
              class="tx-link"
              @click="viewTransactionDetail(scope.row.hash)"
            >
              {{ truncateHash(scope.row.hash) }}
            </a>
          </template>
        </el-table-column>
        <el-table-column prop="type" label="类型" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.type === 'in' ? 'success' : 'warning'" size="small">
              {{ scope.row.type === 'in' ? '转入' : '转出' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额" width="150">
          <template #default="scope">
            <span class="amount-text">{{ scope.row.amount }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="from" label="From" width="200">
          <template #default="scope">
            <span class="address-text">{{ truncateAddress(scope.row.from) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="to" label="To" width="200">
          <template #default="scope">
            <span class="address-text">{{ truncateAddress(scope.row.to) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'confirmed' ? 'success' : 'warning'" size="small">
              {{ scope.row.status === 'confirmed' ? '已确认' : '处理中' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="time" label="时间" width="180">
          <template #default="scope">
            {{ formatTime(scope.row.time) }}
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loading && transactions.length === 0" description="暂无交易记录" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

interface Transaction {
  hash: string
  type: 'in' | 'out'
  amount: string
  from: string
  to: string
  status: string
  time: string
  block_number?: number
  symbol?: string
  gas_fee?: string
  confirmations?: number
}

const chains = ref([
  { id: 'ethereum', name: 'Ethereum' },
  { id: 'bitcoin', name: 'Bitcoin' },
  { id: 'bsc', name: 'BNB Chain' },
  { id: 'solana', name: 'Solana' },
])

const selectedChain = ref('ethereum')
const txHash = ref('')
const loading = ref(false)
const transactions = ref<Transaction[]>([])
const transactionDetail = ref<Transaction | null>(null)

const getAuthHeaders = () => {
  const token = localStorage.getItem('token')
  return token ? { Authorization: `Bearer ${token}` } : {}
}

const queryTransaction = async () => {
  if (!txHash.value) {
    ElMessage.warning('请输入交易哈希')
    return
  }

  loading.value = true
  transactionDetail.value = null
  try {
    const response = await axios.get(
      `${API_BASE_URL}/api/web3/${selectedChain.value}/transaction/${txHash.value}`,
      { headers: getAuthHeaders() }
    )

    if (response.data.success) {
      transactionDetail.value = response.data.data
      ElMessage.success('查询成功')
    }
  } catch (error: any) {
    console.error('Query transaction error:', error)
    ElMessage.error(error.response?.data?.message || '查询失败')
  } finally {
    loading.value = false
  }
}

const viewTransactionDetail = (hash: string) => {
  txHash.value = hash
  queryTransaction()
}

const loadTransactions = async () => {
  loading.value = true
  try {
    const response = await axios.get(
      `${API_BASE_URL}/api/web3/${selectedChain.value}/transaction/${txHash.value || '0'}`,
      { headers: getAuthHeaders() }
    )

    if (response.data.success && response.data.data) {
      const data = response.data.data
      if (Array.isArray(data)) {
        transactions.value = data.slice(0, 50)
      }
    }
  } catch (error: any) {
    console.error('Load transactions error:', error)
  } finally {
    loading.value = false
  }
}

const refreshTransactions = () => {
  if (txHash.value) {
    queryTransaction()
  } else {
    loadTransactions()
  }
}

const truncateAddress = (address: string) => {
  if (!address) return ''
  return `${address.slice(0, 10)}...${address.slice(-8)}`
}

const truncateHash = (hash: string) => {
  if (!hash) return ''
  return `${hash.slice(0, 20)}...`
}

const formatTime = (time: string) => {
  if (!time) return ''
  return new Date(time).toLocaleString('zh-CN')
}

const openInExplorer = () => {
  const explorerUrls: Record<string, string> = {
    ethereum: 'https://etherscan.io/tx/',
    bitcoin: 'https://btc.com/',
    bsc: 'https://bscscan.com/tx/',
    solana: 'https://solscan.io/tx/',
  }
  if (txHash.value) {
    window.open(`${explorerUrls[selectedChain.value] || ''}${txHash.value}`, '_blank')
  }
}

onMounted(() => {
  loadTransactions()
})
</script>

<style scoped>
.transactions-container {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
}

.filters-card {
  margin-bottom: 20px;
}

.filters-form {
  margin-top: 10px;
}

.detail-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.hash-text {
  font-family: monospace;
  font-size: 11px;
  word-break: break-all;
}

.address-text {
  font-family: monospace;
  font-size: 12px;
}

.amount-text {
  font-weight: 600;
  color: #409eff;
}

.tx-link {
  color: #409eff;
  text-decoration: none;
  font-family: monospace;
  font-size: 12px;
  cursor: pointer;
}

.tx-link:hover {
  text-decoration: underline;
}

.tx-actions {
  margin-top: 15px;
  text-align: right;
}

.transactions-list-card {
  margin-bottom: 20px;
}
</style>
