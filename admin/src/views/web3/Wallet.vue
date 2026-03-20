<template>
  <div class="wallet-container">
    <div class="page-header">
      <h2>Web3 钱包</h2>
      <el-button type="primary" @click="refreshBalances" :loading="loading">
        <el-icon><Refresh /></el-icon> 刷新
      </el-button>
    </div>

    <!-- Supported Chains -->
    <el-card class="chains-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span>支持的区块链</span>
        </div>
      </template>
      <div class="chains-grid">
        <div
          v-for="chain in supportedChains"
          :key="chain.id"
          class="chain-item"
          :class="{ active: selectedChain === chain.id }"
          @click="selectedChain = chain.id"
        >
          <span class="chain-icon">{{ chain.icon }}</span>
          <span class="chain-name">{{ chain.name }}</span>
        </div>
      </div>
    </el-card>

    <!-- Wallet Address Input -->
    <el-card class="address-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span>查询钱包</span>
        </div>
      </template>
      <el-form :inline="true" class="address-form">
        <el-form-item label="区块链">
          <el-select v-model="selectedChain" placeholder="选择链" style="width: 150px;">
            <el-option
              v-for="chain in supportedChains"
              :key="chain.id"
              :label="chain.name"
              :value="chain.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="钱包地址">
          <el-input
            v-model="walletAddress"
            placeholder="输入钱包地址"
            style="width: 400px;"
            clearable
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="queryWallet" :loading="loading">
            查询
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- Wallet Info Display -->
    <el-card v-if="walletInfo" class="wallet-info-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span>钱包信息</span>
          <el-tag :type="isAddressValid ? 'success' : 'danger'">
            {{ isAddressValid ? '地址有效' : '地址无效' }}
          </el-tag>
        </div>
      </template>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="区块链">
          {{ walletInfo.chain }}
        </el-descriptions-item>
        <el-descriptions-item label="地址">
          <span class="address-text">{{ walletInfo.address }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="余额">
          <span class="balance-text">{{ walletInfo.balance }} {{ walletInfo.symbol }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="余额 (USD)" v-if="walletInfo.balance_usd">
          ${{ walletInfo.balance_usd }}
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- Recent Transactions -->
    <el-card class="transactions-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span>交易记录</span>
          <el-button size="small" @click="loadTransactions" :loading="loadingTransactions">
            刷新
          </el-button>
        </div>
      </template>
      <el-table :data="transactions" v-loading="loadingTransactions" stripe>
        <el-table-column prop="hash" label="交易哈希" width="200">
          <template #default="scope">
            <a :href="getTxUrl(scope.row.hash)" target="_blank" class="tx-link">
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
            {{ scope.row.amount }} {{ walletInfo?.symbol || '' }}
          </template>
        </el-table-column>
        <el-table-column prop="from" label="From" width="180">
          <template #default="scope">
            <span class="address-text">{{ truncateAddress(scope.row.from) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="to" label="To" width="180">
          <template #default="scope">
            <span class="address-text">{{ truncateAddress(scope.row.to) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="time" label="时间" width="180">
          <template #default="scope">
            {{ formatTime(scope.row.time) }}
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loadingTransactions && transactions.length === 0" description="暂无交易记录" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import axios from 'axios'

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8888'

interface Chain {
  id: string
  name: string
  icon: string
}

interface WalletInfo {
  chain: string
  address: string
  balance: string
  symbol: string
  balance_usd?: string
}

interface Transaction {
  hash: string
  type: 'in' | 'out'
  amount: string
  from: string
  to: string
  time: string
}

const supportedChains = ref<Chain[]>([
  { id: 'ethereum', name: 'Ethereum', icon: 'Ξ' },
  { id: 'bitcoin', name: 'Bitcoin', icon: '₿' },
  { id: 'bsc', name: 'BNB Chain', icon: 'B' },
  { id: 'solana', name: 'Solana', icon: '◎' },
])

const selectedChain = ref('ethereum')
const walletAddress = ref('')
const loading = ref(false)
const loadingTransactions = ref(false)
const walletInfo = ref<WalletInfo | null>(null)
const isAddressValid = ref(false)
const transactions = ref<Transaction[]>([])

const getAuthHeaders = () => {
  const token = localStorage.getItem('token')
  return token ? { Authorization: `Bearer ${token}` } : {}
}

const queryWallet = async () => {
  if (!walletAddress.value) {
    ElMessage.warning('请输入钱包地址')
    return
  }

  loading.value = true
  try {
    const response = await axios.get(
      `${API_BASE_URL}/api/web3/${selectedChain.value}/wallet/${walletAddress.value}`,
      { headers: getAuthHeaders() }
    )

    if (response.data.success) {
      walletInfo.value = response.data.data
      isAddressValid.value = true
      loadTransactions()
      ElMessage.success('查询成功')
    }
  } catch (error: any) {
    console.error('Query wallet error:', error)
    isAddressValid.value = false
    walletInfo.value = null
    ElMessage.error(error.response?.data?.message || '查询失败')
  } finally {
    loading.value = false
  }
}

const loadTransactions = async () => {
  if (!walletAddress.value || !walletInfo.value) return

  loadingTransactions.value = true
  try {
    const response = await axios.get(
      `${API_BASE_URL}/api/web3/${selectedChain.value}/transaction/${walletAddress.value}`,
      { headers: getAuthHeaders() }
    )

    if (response.data.success && response.data.data) {
      const txData = response.data.data
      if (Array.isArray(txData)) {
        transactions.value = txData.slice(0, 20)
      }
    }
  } catch (error: any) {
    console.error('Load transactions error:', error)
    transactions.value = []
  } finally {
    loadingTransactions.value = false
  }
}

const refreshBalances = () => {
  if (walletAddress.value) {
    queryWallet()
  } else {
    ElMessage.info('请先输入钱包地址')
  }
}

const truncateAddress = (address: string) => {
  if (!address) return ''
  return `${address.slice(0, 10)}...${address.slice(-8)}`
}

const truncateHash = (hash: string) => {
  if (!hash) return ''
  return `${hash.slice(0, 16)}...`
}

const formatTime = (time: string) => {
  if (!time) return ''
  return new Date(time).toLocaleString('zh-CN')
}

const getTxUrl = (hash: string) => {
  const explorerUrls: Record<string, string> = {
    ethereum: 'https://etherscan.io/tx/',
    bitcoin: 'https://btc.com/',
    bsc: 'https://bscscan.com/tx/',
    solana: 'https://solscan.io/tx/',
  }
  return `${explorerUrls[selectedChain.value] || ''}${hash}`
}

onMounted(() => {
  // Load supported chains from backend
  axios.get(`${API_BASE_URL}/api/web3/chains`, { headers: getAuthHeaders() })
    .then(res => {
      if (res.data.success && res.data.data.chains) {
        // Update chains if needed
      }
    })
    .catch(console.error)
})
</script>

<style scoped>
.wallet-container {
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

.chains-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chains-grid {
  display: flex;
  gap: 15px;
  flex-wrap: wrap;
}

.chain-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 15px 25px;
  border: 2px solid #e4e7ed;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s;
  min-width: 100px;
}

.chain-item:hover {
  border-color: #409eff;
}

.chain-item.active {
  border-color: #409eff;
  background: #ecf5ff;
}

.chain-icon {
  font-size: 24px;
  margin-bottom: 5px;
}

.chain-name {
  font-size: 14px;
  color: #606266;
}

.address-card {
  margin-bottom: 20px;
}

.address-form {
  margin-top: 10px;
}

.wallet-info-card {
  margin-bottom: 20px;
}

.address-text {
  font-family: monospace;
  font-size: 12px;
}

.balance-text {
  font-size: 18px;
  font-weight: bold;
  color: #409eff;
}

.transactions-card {
  margin-bottom: 20px;
}

.tx-link {
  color: #409eff;
  text-decoration: none;
  font-family: monospace;
  font-size: 12px;
}

.tx-link:hover {
  text-decoration: underline;
}
</style>
