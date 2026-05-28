<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const trades = ref([])
let eventSource = null
let reconnectTimeout = null
let retryDelay = 1000
const maxRetryDelay = 30000

const connectSSE = () => {
  if (reconnectTimeout) {
    clearTimeout(reconnectTimeout)
    reconnectTimeout = null
  }

  const sseUrl = import.meta.env.VITE_SSE_URL || 'http://localhost:8080/cryptos'

  eventSource = new EventSource(sseUrl)
  eventSource.onopen = () => {
    retryDelay = 1000
  }

  eventSource.onmessage = (event) => {
    try {
      const parsed = JSON.parse(event.data)
      const trade = parsed.data

      trades.value.unshift({
        id: trade.trade_id,
        symbol: trade.symbol,
        price: trade.price,
        quantity: trade.quantity,
        time: new Date(trade.trade_time).toLocaleTimeString(),
        isMaker: trade.is_maker
      })

      if (trades.value.length > 10) {
        trades.value.pop()
      }
    } catch (err) {
      if (import.meta.env.VITE_DEV) {
        console.error('Error parsing SSE message:', err)
      }
    }
  }

  eventSource.onerror = (err) => {
    if (import.meta.env.VITE_DEV) {
      console.error('SSE connection error:', err)
    }
    eventSource.close()

    reconnectTimeout = setTimeout(() => {
      connectSSE()
      retryDelay = Math.min(retryDelay * 2, maxRetryDelay)
    }, retryDelay)
  }
}

onMounted(() => {
  connectSSE()
})

onUnmounted(() => {
  if (eventSource) {
    eventSource.close()
  }
  if (reconnectTimeout) {
    clearTimeout(reconnectTimeout)
  }
})

const formatPrice = (price) => {
  return new Intl.NumberFormat('en-US', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2
  }).format(price)
}

const formatQty = (qty) => {
  return new Intl.NumberFormat('en-US', {
    minimumFractionDigits: 5,
    maximumFractionDigits: 5
  }).format(qty)
}
</script>

<template>
  <div class="trade-monitor">
    <h2>Real-time Trades</h2>
    <div class="table-container">
      <table>
        <thead>
          <tr>
            <th>Time</th>
            <th>Symbol</th>
            <th>Price (USDT)</th>
            <th>Quantity</th>
            <th>Type</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="trade in trades" :key="trade.id" :class="{ 'buy': !trade.isMaker, 'sell': trade.isMaker }">
            <td>{{ trade.time }}</td>
            <td>{{ trade.symbol }}</td>
            <td class="price">{{ formatPrice(trade.price) }}</td>
            <td>{{ formatQty(trade.quantity) }}</td>
            <td>
              <span class="badge" :class="!trade.isMaker ? 'buy' : 'sell'">
                {{ !trade.isMaker ? 'BUY' : 'SELL' }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.trade-monitor {
  background-color: var(--surface-color);
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.3);
  width: 100%;
  max-width: 1000px;
  margin: 0 auto;
}

h2 {
  margin-top: 0;
  margin-bottom: 1.5rem;
  color: var(--accent-color);
  text-align: left;
}

.table-container {
  overflow-x: auto;
  max-height: 600px;
  overflow-y: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
}

th {
  padding: 0.75rem;
  border-bottom: 2px solid var(--border-color);
  color: var(--text-secondary);
  font-size: 0.9rem;
  text-transform: uppercase;
  letter-spacing: 0.05rem;
}

td {
  padding: 0.75rem;
  border-bottom: 1px solid var(--border-color);
  font-family: 'Courier New', Courier, monospace;
}

.price {
  font-weight: bold;
}

.buy .price {
  color: var(--buy-color);
}

.sell .price {
  color: var(--sell-color);
}

.badge {
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.75rem;
  font-weight: bold;
}

.badge.buy {
  background-color: rgba(76, 175, 80, 0.2);
  color: var(--buy-color);
}

.badge.sell {
  background-color: rgba(244, 67, 54, 0.2);
  color: var(--sell-color);
}

/* Custom Scrollbar */
.table-container::-webkit-scrollbar {
  width: 6px;
}

.table-container::-webkit-scrollbar-track {
  background: var(--bg-color);
}

.table-container::-webkit-scrollbar-thumb {
  background: var(--border-color);
  border-radius: 3px;
}

.table-container::-webkit-scrollbar-thumb:hover {
  background: #444;
}
</style>
