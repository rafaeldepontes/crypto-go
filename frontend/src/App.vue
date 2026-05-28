<script setup>
import { ref } from 'vue'
import TradeMonitor from './components/TradeMonitor.vue'

const currentTab = ref('dashboard')
</script>

<template>
  <div class="app-container">
    <nav class="sidebar">
      <div class="logo">
        <h1>Crypto Go</h1>
      </div>
      <ul class="nav-links">
        <li :class="{ active: currentTab === 'dashboard' }" @click="currentTab = 'dashboard'">
          <span class="icon">📊</span> Dashboard
        </li>
        <li :class="{ active: currentTab === 'about' }" @click="currentTab = 'about'">
          <span class="icon">ℹ️</span> About
        </li>
      </ul>
      <div class="footer">
        v1.0.0
      </div>
    </nav>

    <main class="content">
      <header class="top-bar">
        <h2>{{ currentTab === 'dashboard' ? 'Market Overview' : 'About Project' }}</h2>
        <div class="status">
          <span class="dot" :class="{ connected: currentTab === 'dashboard' }"></span>
          {{ currentTab === 'dashboard' ? 'Live Stream Active' : 'Offline' }}
        </div>
      </header>

      <section v-if="currentTab === 'dashboard'" class="tab-content">
        <TradeMonitor />
      </section>

      <section v-if="currentTab === 'about'" class="tab-content about-page">
        <div class="card">
          <h3>About Crypto Go</h3>
          <p>This is a real-time cryptocurrency trade monitor built with Go and Vue 3.</p>
          <p>The backend connects to the Binance WebSocket API and streams trade events via Server-Sent Events (SSE).</p>
          <p>Features:</p>
          <ul>
            <li>Real-time trade data visualization</li>
            <li>Dark-themed professional UI</li>
            <li>Efficient SSE communication</li>
          </ul>
        </div>
      </section>
    </main>
  </div>
</template>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
  width: 100vw;
  overflow: hidden;
}

.sidebar {
  width: 260px;
  background-color: var(--surface-color);
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  padding: 1.5rem;
}

.logo h1 {
  font-size: 1.5rem;
  color: var(--accent-color);
  margin: 0;
  margin-bottom: 2rem;
  letter-spacing: -1px;
}

.nav-links {
  list-style: none;
  padding: 0;
  margin: 0;
  flex-grow: 1;
}

.nav-links li {
  padding: 0.75rem 1rem;
  margin-bottom: 0.5rem;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
  color: var(--text-secondary);
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.nav-links li:hover {
  background-color: rgba(255, 255, 255, 0.05);
  color: var(--text-color);
}

.nav-links li.active {
  background-color: rgba(66, 184, 131, 0.1);
  color: var(--accent-color);
  font-weight: bold;
}

.footer {
  font-size: 0.8rem;
  color: var(--text-secondary);
  text-align: center;
}

.content {
  flex-grow: 1;
  display: flex;
  flex-direction: column;
  background-color: var(--bg-color);
}

.top-bar {
  height: 70px;
  padding: 0 2rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid var(--border-color);
}

.top-bar h2 {
  font-size: 1.2rem;
  margin: 0;
}

.status {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.9rem;
  color: var(--text-secondary);
}

.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background-color: #666;
}

.dot.connected {
  background-color: var(--buy-color);
  box-shadow: 0 0 8px var(--buy-color);
}

.tab-content {
  padding: 2rem;
  flex-grow: 1;
  overflow-y: auto;
}

.about-page {
  display: flex;
  justify-content: center;
}

.card {
  background-color: var(--surface-color);
  padding: 2rem;
  border-radius: 8px;
  max-width: 600px;
  width: 100%;
}

.card h3 {
  color: var(--accent-color);
  margin-top: 0;
}

.card p {
  line-height: 1.6;
}

.card ul {
  padding-left: 1.5rem;
}

.card li {
  margin-bottom: 0.5rem;
}
</style>
