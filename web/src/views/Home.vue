<template>
  <div class="home">
    <!-- Hero Section -->
    <section class="hero">
      <div class="hero-bg">
        <div class="glow glow-1"></div>
        <div class="glow glow-2"></div>
        <div class="grid-pattern"></div>
      </div>
      <div class="container">
        <div class="hero-content" data-aos="fade-up">
          <div class="hero-badge">
            <span class="pulse"></span>
            {{ $t('home.hero.badge') }}
          </div>
          <h1 class="hero-title">
            {{ $t('home.hero.title') }}
            <span class="text-gradient">{{ $t('home.hero.titleHighlight') }}</span>
            <br>{{ $t('home.hero.titleSuffix') }}
          </h1>
          <p class="hero-subtitle">
            {{ $t('home.hero.subtitle') }}
            <br>{{ $t('home.hero.subtitle2') }}
          </p>
          <div class="hero-actions">
            <a href="https://github.com/clarkzhu2020/aidecms" class="btn btn-primary" target="_blank">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
                <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
              </svg>
              {{ $t('home.hero.start') }}
            </a>
            <router-link to="/docs" class="btn btn-secondary">
              {{ $t('home.hero.docs') }}
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M5 12h14M12 5l7 7-7 7" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
            </router-link>
          </div>
          <div class="hero-stats">
            <div class="stat">
              <div class="stat-value">100%</div>
              <div class="stat-label">{{ $t('home.hero.stats.go') }}</div>
            </div>
            <div class="stat-divider"></div>
            <div class="stat">
              <div class="stat-value">MIT</div>
              <div class="stat-label">{{ $t('home.hero.stats.mit') }}</div>
            </div>
            <div class="stat-divider"></div>
            <div class="stat">
              <div class="stat-value">AI</div>
              <div class="stat-label">{{ $t('home.hero.stats.ai') }}</div>
            </div>
          </div>
        </div>
        <div class="hero-image" data-aos="fade-left" data-aos-delay="200">
          <div class="code-window glass">
            <div class="window-header">
              <div class="window-dots">
                <span></span><span></span><span></span>
              </div>
              <div class="window-title">main.go</div>
            </div>
            <pre class="code-content"><code>package main

import (
    "github.com/clarkzhu2020/aidecms/pkg/framework"
    "github.com/clarkzhu2020/aidecms/routes"
)

func main() {
    // 初始化应用
    app := framework.NewApplication()
    
    // 启动核心组件
    app.Boot()
    
    // 注册路由
    routes.RegisterRoutes(app)
    
    // 运行服务 🚀
    app.Run()
}</code></pre>
          </div>
        </div>
      </div>
    </section>

    <!-- Innovation Highlights Section -->
    <section class="highlights">
      <div class="container">
        <div class="section-header" data-aos="fade-up">
          <h2>{{ $t('home.highlights.title') }}</h2>
          <p>{{ $t('home.highlights.subtitle') }}</p>
        </div>
        <div class="highlights-grid">
          <div class="highlight-card" data-aos="fade-up" data-aos-delay="0">
            <div class="card-bg"></div>
            <div class="highlight-icon ai">
              <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 2a10 10 0 1 0 10 10A10 10 0 0 0 12 2zm0 14a4 4 0 1 1 4-4 4 4 0 0 1-4 4z"/></svg>
            </div>
            <h3>{{ $t('home.highlights.ai.title') }}</h3>
            <p>{{ $t('home.highlights.ai.desc') }}</p>
          </div>
          <div class="highlight-card" data-aos="fade-up" data-aos-delay="100">
            <div class="card-bg"></div>
            <div class="highlight-icon web3">
              <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M20 12V8H6a2 2 0 0 1-2-2c0-1.1.9-2 2-2h12v4"/><path d="M4 6v12c0 1.1.9 2 2 2h14v-4"/><path d="M18 12a2 2 0 0 0-2 2c0 1.1.9 2 2 2h4v-4h-4z"/></svg>
            </div>
            <h3>{{ $t('home.highlights.web3.title') }}</h3>
            <p>{{ $t('home.highlights.web3.desc') }}</p>
          </div>
          <div class="highlight-card" data-aos="fade-up" data-aos-delay="200">
            <div class="card-bg"></div>
            <div class="highlight-icon exchange">
              <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 3v18h18"/><path d="M18.7 8l-5.1 5.2-2.8-2.7L7 14.3"/></svg>
            </div>
            <h3>{{ $t('home.highlights.exchange.title') }}</h3>
            <p>{{ $t('home.highlights.exchange.desc') }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- Features Section -->
    <section class="features">
      <div class="container">
        <div class="section-header" data-aos="fade-up">
          <h2>{{ $t('home.features.title') }}</h2>
          <p>{{ $t('home.features.subtitle') }}</p>
        </div>

        <div class="features-grid">
          <div class="feature-card" v-for="(feature, index) in features" :key="index" data-aos="fade-up" :data-aos-delay="index * 50">
            <div class="feature-icon">
              <component :is="feature.icon" />
            </div>
            <h3>{{ $t(feature.titleKey) }}</h3>
            <p>{{ $t(feature.descKey) }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- System Components Section -->
    <section class="system-components">
      <div class="container">
        <div class="section-header" data-aos="fade-up">
          <h2>{{ $t('home.systemComponents.title') }}</h2>
          <p>{{ $t('home.systemComponents.subtitle') }}</p>
        </div>

        <div class="components-grid">
          <div class="component-card" v-for="(comp, index) in systemComponents" :key="index" data-aos="fade-up" :data-aos-delay="index * 100">
            <div class="component-icon" :class="comp.color">
              <component :is="comp.icon" />
            </div>
            <h4>{{ $t(comp.titleKey) }}</h4>
            <p>{{ $t(comp.descKey) }}</p>
            <ul class="component-features">
              <li v-for="(item, i) in comp.featureKeys" :key="i">{{ $t(item) }}</li>
            </ul>
          </div>
        </div>
      </div>
    </section>

    <!-- Smart Customer Service Section -->
    <section class="smart-customer-service">
      <div class="service-bg">
        <div class="glow glow-4"></div>
      </div>
      <div class="container">
        <div class="service-content">
          <div class="service-text" data-aos="fade-right">
            <div class="badge featured">
              <span class="pulse"></span>
              {{ $t('home.smartCustomerService.badge') }}
            </div>
            <h2>{{ $t('home.smartCustomerService.title') }}</h2>
            <p>{{ $t('home.smartCustomerService.subtitle') }}</p>

            <div class="service-features">
              <div class="service-feature">
                <div class="feature-icon-small">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M12 2v20M2 12h20"/>
                    <circle cx="12" cy="12" r="3"/>
                  </svg>
                </div>
                <div>
                  <strong>{{ $t('home.smartCustomerService.features.rag.title') }}</strong>
                  <p>{{ $t('home.smartCustomerService.features.rag.desc') }}</p>
                </div>
              </div>
              <div class="service-feature">
                <div class="feature-icon-small">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/>
                  </svg>
                </div>
                <div>
                  <strong>{{ $t('home.smartCustomerService.features.multiTurn.title') }}</strong>
                  <p>{{ $t('home.smartCustomerService.features.multiTurn.desc') }}</p>
                </div>
              </div>
              <div class="service-feature">
                <div class="feature-icon-small">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/>
                  </svg>
                </div>
                <div>
                  <strong>{{ $t('home.smartCustomerService.features.confidence.title') }}</strong>
                  <p>{{ $t('home.smartCustomerService.features.confidence.desc') }}</p>
                </div>
              </div>
              <div class="service-feature">
                <div class="feature-icon-small">
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/>
                  </svg>
                </div>
                <div>
                  <strong>{{ $t('home.smartCustomerService.features.handover.title') }}</strong>
                  <p>{{ $t('home.smartCustomerService.features.handover.desc') }}</p>
                </div>
              </div>
            </div>

            <div class="service-actions">
              <router-link to="/customer-service-demo" class="btn btn-primary">
                {{ $t('home.smartCustomerService.tryIt') }}
              </router-link>
              <router-link to="/docs#css-api" class="btn btn-outline">
                {{ $t('home.smartCustomerService.viewDocs') }}
              </router-link>
            </div>
          </div>

          <div class="service-demo" data-aos="fade-left">
            <div class="chat-preview glass">
              <div class="chat-header">
                <div class="agent-avatar">🤖</div>
                <div class="agent-info">
                  <span class="agent-name">{{ $t('home.smartCustomerService.demo.agentName') }}</span>
                  <span class="agent-status online">{{ $t('home.smartCustomerService.demo.online') }}</span>
                </div>
              </div>
              <div class="chat-messages">
                <div class="message user">
                  <span>{{ $t('home.smartCustomerService.demo.userMessage') }}</span>
                </div>
                <div class="message assistant">
                  <div class="message-content">
                    <p>{{ $t('home.smartCustomerService.demo.assistantMessage1') }}</p>
                    <p>1. {{ $t('home.smartCustomerService.demo.step1') }}</p>
                    <p>2. {{ $t('home.smartCustomerService.demo.step2') }}</p>
                    <p>3. {{ $t('home.smartCustomerService.demo.step3') }}</p>
                    <div class="confidence">
                      <span>{{ $t('home.smartCustomerService.demo.confidence') }}: 92%</span>
                      <div class="confidence-bar"><div class="fill high" style="width: 92%"></div></div>
                    </div>
                    <div class="sources">
                      <span>📚 {{ $t('home.smartCustomerService.demo.sources') }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Payment & Exchange Section -->
    <section class="payment-exchange-section">
      <div class="container">
        <div class="section-header" data-aos="fade-up">
          <h2>{{ $t('home.paymentExchange.title') }}</h2>
          <p>{{ $t('home.paymentExchange.subtitle') }}</p>
        </div>

        <div class="payment-grid">
          <!-- Payment Gateways -->
          <div class="payment-group" data-aos="fade-up" data-aos-delay="0">
            <div class="group-header">
              <div class="group-icon payment">
                <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <rect x="1" y="4" width="22" height="16" rx="2" ry="2"/>
                  <line x1="1" y1="10" x2="23" y2="10"/>
                </svg>
              </div>
              <h3>{{ $t('home.paymentExchange.paymentGateway') }}</h3>
            </div>
            <div class="gateway-list">
              <div class="gateway-item">
                <div class="gateway-logo stripe">
                  <span>Stripe</span>
                </div>
                <div class="gateway-info">
                  <strong>{{ $t('home.paymentExchange.stripe.title') }}</strong>
                  <p>{{ $t('home.paymentExchange.stripe.desc') }}</p>
                  <div class="gateway-features">
                    <span class="tag">{{ $t('home.paymentExchange.stripe.features.0') }}</span>
                    <span class="tag">{{ $t('home.paymentExchange.stripe.features.1') }}</span>
                    <span class="tag">{{ $t('home.paymentExchange.stripe.features.2') }}</span>
                  </div>
                </div>
              </div>
              <div class="gateway-item">
                <div class="gateway-logo paypal">
                  <span>PayPal</span>
                </div>
                <div class="gateway-info">
                  <strong>{{ $t('home.paymentExchange.paypal.title') }}</strong>
                  <p>{{ $t('home.paymentExchange.paypal.desc') }}</p>
                  <div class="gateway-features">
                    <span class="tag">{{ $t('home.paymentExchange.paypal.features.0') }}</span>
                    <span class="tag">{{ $t('home.paymentExchange.paypal.features.1') }}</span>
                    <span class="tag">{{ $t('home.paymentExchange.paypal.features.2') }}</span>
                  </div>
                </div>
              </div>
              <div class="gateway-item">
                <div class="gateway-logo moonpay">
                  <span>MoonPay</span>
                </div>
                <div class="gateway-info">
                  <strong>{{ $t('home.paymentExchange.moonpay.title') }}</strong>
                  <p>{{ $t('home.paymentExchange.moonpay.desc') }}</p>
                  <div class="gateway-features">
                    <span class="tag">{{ $t('home.paymentExchange.moonpay.features.0') }}</span>
                    <span class="tag">{{ $t('home.paymentExchange.moonpay.features.1') }}</span>
                    <span class="tag">{{ $t('home.paymentExchange.moonpay.features.2') }}</span>
                  </div>
                </div>
              </div>
              <div class="gateway-item">
                <div class="gateway-logo coinbase">
                  <span>Coinbase</span>
                </div>
                <div class="gateway-info">
                  <strong>{{ $t('home.paymentExchange.coinbase.title') }}</strong>
                  <p>{{ $t('home.paymentExchange.coinbase.desc') }}</p>
                  <div class="gateway-features">
                    <span class="tag">{{ $t('home.paymentExchange.coinbase.features.0') }}</span>
                    <span class="tag">{{ $t('home.paymentExchange.coinbase.features.1') }}</span>
                    <span class="tag">{{ $t('home.paymentExchange.coinbase.features.2') }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Exchange -->
          <div class="payment-group" data-aos="fade-up" data-aos-delay="200">
            <div class="group-header">
              <div class="group-icon exchange">
                <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M3 3v18h18"/>
                  <path d="M18 17V9"/>
                  <path d="M13 17V5"/>
                  <path d="M8 17v-3"/>
                </svg>
              </div>
              <h3>{{ $t('home.paymentExchange.exchange') }}</h3>
            </div>
            <div class="exchange-card kucoin">
              <div class="exchange-header">
                <div class="exchange-logo">
                  <span>KuCoin</span>
                </div>
                <div class="exchange-badge">{{ $t('home.paymentExchange.kucoin.badge') }}</div>
              </div>
              <div class="exchange-content">
                <ul class="exchange-features">
                  <li v-for="(_, i) in $tm('home.paymentExchange.kucoin.features')" :key="i">
                    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/>
                      <polyline points="22 4 12 14.01 9 11.01"/>
                    </svg>
                    <span>{{ $t('home.paymentExchange.kucoin.features[' + i + ']') }}</span>
                  </li>
                </ul>
                <div class="exchange-demo">
                  <div class="demo-header">{{ $t('home.paymentExchange.kucoin.demoTitle') }}</div>
                  <pre><code>POST /api/kucoin/orders
{
  "clientOid": "buy-btc-001",
  "symbol": "BTC-USDT",
  "side": "buy",
  "type": "limit",
  "price": "45000.00",
  "size": "0.001"
}</code></pre>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Stats Section -->
    <section class="stats-section">
      <div class="container">
        <div class="stats-grid">
          <div class="stat-box" data-aos="fade-up" data-aos-delay="0">
            <div class="stat-number">40+</div>
            <div class="stat-text">{{ $t('home.stats.cli') }}</div>
          </div>
          <div class="stat-box" data-aos="fade-up" data-aos-delay="100">
            <div class="stat-number">9</div>
            <div class="stat-text">{{ $t('home.stats.core') }}</div>
          </div>
          <div class="stat-box" data-aos="fade-up" data-aos-delay="200">
            <div class="stat-number">4+</div>
            <div class="stat-text">{{ $t('home.stats.payment') }}</div>
          </div>
          <div class="stat-box" data-aos="fade-up" data-aos-delay="300">
            <div class="stat-number">100%</div>
            <div class="stat-text">{{ $t('home.stats.coverage') }}</div>
          </div>
        </div>
      </div>
    </section>

    <!-- CTA Section -->
    <section class="cta">
      <div class="cta-bg">
        <div class="glow glow-3"></div>
      </div>
      <div class="container">
        <div class="cta-content" data-aos="zoom-in">
          <h2>{{ $t('home.cta.title') }}</h2>
          <p>{{ $t('home.cta.subtitle') }}</p>
          <div class="cta-actions">
            <a href="https://github.com/clarkzhu2020/aidecms" class="btn btn-primary btn-large" target="_blank">
              {{ $t('home.cta.github') }}
            </a>
            <router-link to="/docs" class="btn btn-secondary btn-large">
              {{ $t('home.cta.docs') }}
            </router-link>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { h } from 'vue'

const features = [
  {
    titleKey: 'home.features.items.performance.title',
    descKey: 'home.features.items.performance.desc',
    icon: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M13 2L3 14h9l-1 8 10-12h-9l1-8z' })
    ])
  },
  {
    titleKey: 'home.features.items.ai.title',
    descKey: 'home.features.items.ai.desc',
    icon: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M12 2v20M2 12h20' }),
      h('circle', { cx: 12, cy: 12, r: 3 })
    ])
  },
  {
    titleKey: 'home.features.items.cms.title',
    descKey: 'home.features.items.cms.desc',
    icon: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('rect', { x: 3, y: 3, width: 18, height: 18, rx: 2 }),
      h('path', { d: 'M9 3v18M3 9h18M3 15h18' })
    ])
  },
  {
    titleKey: 'home.features.items.cron.title',
    descKey: 'home.features.items.cron.desc',
    icon: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('circle', { cx: 12, cy: 12, r: 10 }),
      h('polyline', { points: '12 6 12 12 16 14' })
    ])
  },
  {
    titleKey: 'home.features.items.queue.title',
    descKey: 'home.features.items.queue.desc',
    icon: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M4 6h16M4 12h16M4 18h16' })
    ])
  },
  {
    titleKey: 'home.features.items.security.title',
    descKey: 'home.features.items.security.desc',
    icon: h('svg', { width: 24, height: 24, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z' })
    ])
  }
]

const systemComponents = [
  {
    titleKey: 'home.systemComponents.items.event.title',
    descKey: 'home.systemComponents.items.event.desc',
    featureKeys: ['home.systemComponents.items.event.features.0', 'home.systemComponents.items.event.features.1', 'home.systemComponents.items.event.features.2', 'home.systemComponents.items.event.features.3'],
    color: 'blue',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M13 2L3 14h9l-1 8 10-12h-9l1-8z' })
    ])
  },
  {
    titleKey: 'home.systemComponents.items.rateLimit.title',
    descKey: 'home.systemComponents.items.rateLimit.desc',
    featureKeys: ['home.systemComponents.items.rateLimit.features.0', 'home.systemComponents.items.rateLimit.features.1', 'home.systemComponents.items.rateLimit.features.2', 'home.systemComponents.items.rateLimit.features.3'],
    color: 'purple',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z' })
    ])
  },
  {
    titleKey: 'home.systemComponents.items.health.title',
    descKey: 'home.systemComponents.items.health.desc',
    featureKeys: ['home.systemComponents.items.health.features.0', 'home.systemComponents.items.health.features.1', 'home.systemComponents.items.health.features.2', 'home.systemComponents.items.health.features.3'],
    color: 'green',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M22 12h-4l-3 9L9 3l-3 9H2' })
    ])
  },
  {
    titleKey: 'home.systemComponents.items.mail.title',
    descKey: 'home.systemComponents.items.mail.desc',
    featureKeys: ['home.systemComponents.items.mail.features.0', 'home.systemComponents.items.mail.features.1', 'home.systemComponents.items.mail.features.2', 'home.systemComponents.items.mail.features.3'],
    color: 'orange',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z' }),
      h('polyline', { points: '22,6 12,13 2,6' })
    ])
  },
  {
    titleKey: 'home.systemComponents.items.storage.title',
    descKey: 'home.systemComponents.items.storage.desc',
    featureKeys: ['home.systemComponents.items.storage.features.0', 'home.systemComponents.items.storage.features.1', 'home.systemComponents.items.storage.features.2', 'home.systemComponents.items.storage.features.3'],
    color: 'cyan',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4' }),
      h('polyline', { points: '17 8 12 3 7 8' }),
      h('line', { x1: 12, y1: 3, x2: 12, y2: 15 })
    ])
  },
  {
    titleKey: 'home.systemComponents.items.session.title',
    descKey: 'home.systemComponents.items.session.desc',
    featureKeys: ['home.systemComponents.items.session.features.0', 'home.systemComponents.items.session.features.1', 'home.systemComponents.items.session.features.2', 'home.systemComponents.items.session.features.3'],
    color: 'pink',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('rect', { x: 3, y: 11, width: 18, height: 11, rx: 2, ry: 2 }),
      h('path', { d: 'M7 11V7a5 5 0 0 1 10 0v4' })
    ])
  },
  {
    titleKey: 'home.systemComponents.items.multiMail.title',
    descKey: 'home.systemComponents.items.multiMail.desc',
    featureKeys: ['home.systemComponents.items.multiMail.features.0', 'home.systemComponents.items.multiMail.features.1', 'home.systemComponents.items.multiMail.features.2', 'home.systemComponents.items.multiMail.features.3'],
    color: 'indigo',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z' }),
      h('polyline', { points: '22,6 12,13 2,6' }),
      h('line', { x1: 2, y1: 22, x2: 22, y2: 22 })
    ])
  },
  {
    titleKey: 'home.systemComponents.items.payment.title',
    descKey: 'home.systemComponents.items.payment.desc',
    featureKeys: ['home.systemComponents.items.payment.features.0', 'home.systemComponents.items.payment.features.1', 'home.systemComponents.items.payment.features.2', 'home.systemComponents.items.payment.features.3'],
    color: 'emerald',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('rect', { x: 1, y: 4, width: 22, height: 16, rx: 2, ry: 2 }),
      h('line', { x1: 1, y1: 10, x2: 23, y2: 10 })
    ])
  },
  {
    titleKey: 'home.systemComponents.items.kucoin.title',
    descKey: 'home.systemComponents.items.kucoin.desc',
    featureKeys: ['home.systemComponents.items.kucoin.features.0', 'home.systemComponents.items.kucoin.features.1', 'home.systemComponents.items.kucoin.features.2', 'home.systemComponents.items.kucoin.features.3'],
    color: 'amber',
    icon: h('svg', { width: 32, height: 32, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2 }, [
      h('path', { d: 'M3 3v18h18' }),
      h('path', { d: 'M18 17V9' }),
      h('path', { d: 'M13 17V5' }),
      h('path', { d: 'M8 17v-3' })
    ])
  }
]
</script>

<style scoped>
/* Hero Section */
.hero {
  position: relative;
  min-height: 100vh;
  display: flex;
  align-items: center;
  padding: 120px 0 80px;
  overflow: hidden;
}

.hero-bg {
  position: absolute;
  inset: 0;
  z-index: -1;
  overflow: hidden;
}

.grid-pattern {
  position: absolute;
  inset: 0;
  background-image: 
    linear-gradient(rgba(99, 102, 241, 0.05) 1px, transparent 1px),
    linear-gradient(90deg, rgba(99, 102, 241, 0.05) 1px, transparent 1px);
  background-size: 40px 40px;
  mask-image: radial-gradient(circle at center, black 40%, transparent 80%);
}

.glow {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.4;
  animation: float 10s ease-in-out infinite;
}

.glow-1 {
  top: -10%;
  right: -10%;
  width: 500px;
  height: 500px;
  background: var(--primary-color);
}

.glow-2 {
  bottom: -10%;
  left: -10%;
  width: 400px;
  height: 400px;
  background: var(--secondary-color);
  animation-delay: -5s;
}

.hero .container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 4rem;
  align-items: center;
}

.hero-badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  background: rgba(99, 102, 241, 0.1);
  color: var(--primary-color);
  border-radius: 20px;
  font-size: 0.875rem;
  font-weight: 600;
  margin-bottom: 1.5rem;
  border: 1px solid rgba(99, 102, 241, 0.2);
}

.pulse {
  width: 8px;
  height: 8px;
  background: var(--primary-color);
  border-radius: 50%;
  box-shadow: 0 0 0 rgba(99, 102, 241, 0.4);
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0% { box-shadow: 0 0 0 0 rgba(99, 102, 241, 0.4); }
  70% { box-shadow: 0 0 0 10px rgba(99, 102, 241, 0); }
  100% { box-shadow: 0 0 0 0 rgba(99, 102, 241, 0); }
}

.hero-title {
  font-size: 4rem;
  line-height: 1.1;
  margin-bottom: 1.5rem;
  background: linear-gradient(to bottom, var(--text-primary), var(--text-secondary));
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.hero-subtitle {
  font-size: 1.25rem;
  color: var(--text-secondary);
  margin-bottom: 2.5rem;
  line-height: 1.6;
}

.hero-actions {
  display: flex;
  gap: 1rem;
  margin-bottom: 3rem;
}

.hero-stats {
  display: flex;
  align-items: center;
  gap: 2rem;
}

.stat-value {
  font-size: 1.5rem;
  font-weight: 700;
  color: var(--text-primary);
}

.stat-label {
  font-size: 0.875rem;
  color: var(--text-tertiary);
}

.stat-divider {
  width: 1px;
  height: 40px;
  background: var(--border-color);
}

/* Code Window */
.code-window {
  background: #1e293b;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: var(--shadow-xl);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.window-header {
  background: rgba(15, 23, 42, 0.5);
  padding: 12px 16px;
  display: flex;
  align-items: center;
  gap: 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.window-dots {
  display: flex;
  gap: 6px;
}

.window-dots span {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}

.window-dots span:nth-child(1) { background: #ef4444; }
.window-dots span:nth-child(2) { background: #f59e0b; }
.window-dots span:nth-child(3) { background: #10b981; }

.window-title {
  color: #94a3b8;
  font-size: 0.875rem;
  font-family: var(--font-mono);
}

.code-content {
  padding: 24px;
  color: #e2e8f0;
  font-family: var(--font-mono);
  font-size: 0.875rem;
  line-height: 1.6;
  overflow-x: auto;
}

/* Highlights Section */
.highlights {
  padding: 100px 0;
  background: var(--bg-secondary);
}

.section-header {
  text-align: center;
  margin-bottom: 4rem;
}

.section-header h2 {
  margin-bottom: 1rem;
}

.section-header p {
  color: var(--text-secondary);
  font-size: 1.125rem;
}

.highlights-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 2rem;
}

.highlight-card {
  position: relative;
  background: var(--bg-color);
  padding: 2.5rem;
  border-radius: 16px;
  box-shadow: var(--shadow-md);
  transition: all 0.3s ease;
  overflow: hidden;
  border: 1px solid var(--border-color);
}

.highlight-card:hover {
  transform: translateY(-5px);
  box-shadow: var(--shadow-xl);
  border-color: var(--primary-color);
}

.highlight-icon {
  width: 64px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 16px;
  margin-bottom: 1.5rem;
  color: white;
}

.highlight-icon.ai { background: linear-gradient(135deg, #818cf8, #6366f1); }
.highlight-icon.web3 { background: linear-gradient(135deg, #38bdf8, #0ea5e9); }
.highlight-icon.exchange { background: linear-gradient(135deg, #fbbf24, #f59e0b); }

.highlight-card h3 {
  margin-bottom: 1rem;
  font-size: 1.25rem;
}

.highlight-card p {
  color: var(--text-secondary);
  font-size: 0.95rem;
}

/* Features Section */
.features {
  padding: 100px 0;
}

.features-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 2rem;
}

.feature-card {
  padding: 2rem;
  border-radius: 12px;
  background: var(--bg-secondary);
  transition: all 0.3s ease;
}

.feature-card:hover {
  background: white;
  box-shadow: var(--shadow-lg);
  transform: translateY(-3px);
}

.feature-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: white;
  border-radius: 12px;
  color: var(--primary-color);
  margin-bottom: 1rem;
  box-shadow: var(--shadow-sm);
}

.feature-card h3 {
  font-size: 1.125rem;
  margin-bottom: 0.5rem;
}

.feature-card p {
  color: var(--text-secondary);
  font-size: 0.9rem;
}

/* CTA Section */
.cta {
  position: relative;
  padding: 100px 0;
  overflow: hidden;
}

.cta-bg {
  position: absolute;
  inset: 0;
  background: var(--bg-secondary);
  z-index: -1;
}

.glow-3 {
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 600px;
  height: 600px;
  background: var(--accent-color);
  opacity: 0.1;
}

.cta-content {
  text-align: center;
  max-width: 600px;
  margin: 0 auto;
}

.cta-content h2 {
  margin-bottom: 1rem;
}

.cta-content p {
  color: var(--text-secondary);
  margin-bottom: 2.5rem;
  font-size: 1.25rem;
}

.cta-actions {
  display: flex;
  justify-content: center;
  gap: 1rem;
}

.btn-large {
  padding: 1rem 2rem;
  font-size: 1.125rem;
}

/* System Components Section */
.system-components {
  padding: 100px 0;
  background: var(--bg-secondary);
}

.components-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 2rem;
}

.component-card {
  background: var(--bg-color);
  padding: 2rem;
  border-radius: 16px;
  box-shadow: var(--shadow-md);
  border: 1px solid var(--border-color);
  transition: all 0.3s ease;
}

.component-card:hover {
  transform: translateY(-5px);
  box-shadow: var(--shadow-xl);
  border-color: var(--primary-color);
}

.component-icon {
  width: 64px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 16px;
  color: white;
  margin-bottom: 1.5rem;
}

.component-icon.blue { background: linear-gradient(135deg, #3b82f6, #2563eb); }
.component-icon.purple { background: linear-gradient(135deg, #8b5cf6, #7c3aed); }
.component-icon.green { background: linear-gradient(135deg, #10b981, #059669); }
.component-icon.orange { background: linear-gradient(135deg, #f59e0b, #d97706); }
.component-icon.cyan { background: linear-gradient(135deg, #06b6d4, #0891b2); }
.component-icon.pink { background: linear-gradient(135deg, #ec4899, #db2777); }

.component-card h4 {
  font-size: 1.25rem;
  margin-bottom: 0.75rem;
}

.component-card p {
  color: var(--text-secondary);
  font-size: 0.95rem;
  margin-bottom: 1.5rem;
}

.component-features {
  list-style: none;
  padding: 0;
  margin: 0;
}

.component-features li {
  padding: 4px 0;
  color: var(--text-secondary);
  font-size: 0.875rem;
  display: flex;
  align-items: center;
  gap: 8px;
}

.component-features li::before {
  content: '•';
  color: var(--primary-color);
  font-weight: bold;
}

/* Smart Customer Service Section */
.smart-customer-service {
  position: relative;
  padding: 100px 0;
  overflow: hidden;
}

.service-bg {
  position: absolute;
  inset: 0;
  background: var(--bg-color);
  z-index: -1;
}

.glow-4 {
  top: 30%;
  right: -10%;
  width: 500px;
  height: 500px;
  background: var(--primary-color);
  opacity: 0.08;
}

.service-content {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 4rem;
  align-items: center;
}

.service-text .badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  background: linear-gradient(135deg, rgba(99, 102, 241, 0.15), rgba(118, 75, 162, 0.15));
  color: var(--primary-color);
  border-radius: 20px;
  font-size: 0.875rem;
  font-weight: 600;
  margin-bottom: 1.5rem;
}

.service-text h2 {
  font-size: 2.5rem;
  margin-bottom: 1rem;
  background: linear-gradient(135deg, var(--primary-color), var(--secondary-color));
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.service-text > p {
  font-size: 1.125rem;
  color: var(--text-secondary);
  margin-bottom: 2.5rem;
  line-height: 1.7;
}

.service-features {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1.5rem;
  margin-bottom: 2.5rem;
}

.service-feature {
  display: flex;
  gap: 12px;
}

.feature-icon-small {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(99, 102, 241, 0.1);
  border-radius: 10px;
  color: var(--primary-color);
  flex-shrink: 0;
}

.service-feature strong {
  display: block;
  font-size: 0.95rem;
  color: var(--text-primary);
  margin-bottom: 2px;
}

.service-feature p {
  font-size: 0.85rem;
  color: var(--text-secondary);
  margin: 0;
}

.service-actions {
  display: flex;
  gap: 1rem;
}

/* Chat Preview */
.chat-preview {
  background: white;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: var(--shadow-xl);
  border: 1px solid var(--border-color);
}

.chat-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: white;
}

.agent-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  background: rgba(255, 255, 255, 0.2);
}

.agent-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.agent-name {
  font-weight: 600;
  font-size: 0.95rem;
}

.agent-status {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 0.8rem;
  opacity: 0.9;
}

.agent-status::before {
  content: '';
  width: 8px;
  height: 8px;
  background: #52c41a;
  border-radius: 50%;
}

.chat-messages {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.message {
  max-width: 80%;
  padding: 12px 16px;
  border-radius: 12px;
  font-size: 0.9rem;
  line-height: 1.5;
}

.message.user {
  background: #667eea;
  color: white;
  align-self: flex-end;
  border-radius: 12px 12px 0 12px;
}

.message.assistant {
  background: #f5f5f5;
  color: var(--text-primary);
  align-self: flex-start;
  border-radius: 12px 12px 12px 0;
}

.message-content p {
  margin: 0 0 8px 0;
  font-size: 0.85rem;
  color: var(--text-primary);
}

.message-content p:last-child {
  margin-bottom: 0;
}

.confidence {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 8px 0;
  font-size: 0.75rem;
  color: var(--text-secondary);
}

.confidence-bar {
  flex: 1;
  height: 4px;
  background: #e5e5e5;
  border-radius: 2px;
  overflow: hidden;
}

.confidence-bar .fill {
  height: 100%;
  transition: width 0.3s ease;
}

.confidence-bar .fill.high {
  background: #52c41a;
}

.sources {
  font-size: 0.75rem;
  color: var(--text-secondary);
  background: white;
  padding: 8px 12px;
  border-radius: 6px;
  border-left: 3px solid #1890ff;
}

/* Stats Section */
.stats-section {
  padding: 80px 0;
  background: linear-gradient(135deg, var(--primary-color), var(--secondary-color));
  color: white;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 2rem;
}

.stat-box {
  text-align: center;
  padding: 2rem;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  backdrop-filter: blur(10px);
}

.stat-number {
  font-size: 2.5rem;
  font-weight: 800;
  margin-bottom: 0.5rem;
}

.stat-text {
  font-size: 0.95rem;
  opacity: 0.9;
}

/* Responsive */
@media (max-width: 968px) {
  .hero .container {
    grid-template-columns: 1fr;
    text-align: center;
  }

  .hero-actions, .hero-stats {
    justify-content: center;
  }

  .hero-image {
    margin-top: 3rem;
  }

  .highlights-grid, .features-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .components-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .service-content {
    grid-template-columns: 1fr;
    gap: 3rem;
  }

  .service-features {
    grid-template-columns: 1fr;
  }

  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 640px) {
  .hero-title {
    font-size: 2.5rem;
  }

  .highlights-grid, .features-grid, .components-grid {
    grid-template-columns: 1fr;
  }

  .service-actions {
    flex-direction: column;
  }

  .cta-actions {
    flex-direction: column;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }
}

/* Payment & Exchange Section */
.payment-exchange-section {
  padding: 100px 0;
  background: var(--bg-secondary);
}

.payment-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 3rem;
  margin-top: 3rem;
}

.payment-group {
  background: white;
  border-radius: 20px;
  padding: 2rem;
  box-shadow: var(--shadow-lg);
  border: 1px solid var(--border-color);
}

.group-header {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 2rem;
  padding-bottom: 1.5rem;
  border-bottom: 2px solid var(--border-color);
}

.group-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  color: white;
}

.group-icon.payment {
  background: linear-gradient(135deg, #10b981, #059669);
}

.group-icon.exchange {
  background: linear-gradient(135deg, #f59e0b, #d97706);
}

.group-header h3 {
  font-size: 1.5rem;
  font-weight: 700;
  margin: 0;
}

/* Gateway List */
.gateway-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.gateway-item {
  display: flex;
  gap: 1rem;
  padding: 1rem;
  border-radius: 12px;
  background: var(--bg-secondary);
  transition: all 0.3s ease;
}

.gateway-item:hover {
  background: white;
  box-shadow: var(--shadow-md);
  transform: translateX(5px);
}

.gateway-logo {
  width: 60px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  font-weight: 700;
  font-size: 0.85rem;
  color: white;
  flex-shrink: 0;
}

.gateway-logo.stripe {
  background: linear-gradient(135deg, #635bff, #4a46e5);
}

.gateway-logo.paypal {
  background: linear-gradient(135deg, #00457c, #003087);
}

.gateway-logo.moonpay {
  background: linear-gradient(135deg, #f59e0b, #d97706);
}

.gateway-logo.coinbase {
  background: linear-gradient(135deg, #0052ff, #0033cc);
}

.gateway-info {
  flex: 1;
}

.gateway-info strong {
  display: block;
  margin-bottom: 0.25rem;
  font-size: 0.95rem;
}

.gateway-info p {
  font-size: 0.85rem;
  color: var(--text-secondary);
  margin: 0 0 0.75rem 0;
}

.gateway-features {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.tag {
  font-size: 0.75rem;
  padding: 0.25rem 0.75rem;
  background: var(--primary-color);
  color: white;
  border-radius: 100px;
}

/* Exchange Card */
.exchange-card {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.exchange-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.exchange-logo {
  width: 100px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1a1a2e, #16213e);
  border-radius: 8px;
  color: #00d4aa;
  font-weight: 700;
}

.exchange-badge {
  padding: 0.5rem 1rem;
  background: linear-gradient(135deg, #00d4aa, #00b899);
  color: #1a1a2e;
  border-radius: 100px;
  font-weight: 600;
  font-size: 0.85rem;
}

.exchange-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.exchange-features {
  list-style: none;
  padding: 0;
  margin: 0 0 1.5rem 0;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.exchange-features li {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  font-size: 0.9rem;
  color: var(--text-secondary);
  line-height: 1.5;
  padding: 0.5rem;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.02);
}

.exchange-features li svg {
  flex-shrink: 0;
  color: #00d4aa;
  margin-top: 2px;
}

.exchange-features li span {
  word-break: break-word;
  overflow-wrap: break-word;
}

.exchange-demo {
  background: #1a1a2e;
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid rgba(0, 212, 170, 0.2);
}

.demo-header {
  padding: 0.75rem 1rem;
  background: rgba(0, 212, 170, 0.1);
  color: #00d4aa;
  font-size: 0.85rem;
  font-weight: 600;
}

.exchange-demo pre {
  margin: 0;
  padding: 1rem;
  overflow-x: auto;
  background: rgba(0, 0, 0, 0.3);
}

.exchange-demo code {
  font-size: 0.8rem;
  color: #a0a0b0;
  font-family: 'Monaco', 'Menlo', monospace;
  display: block;
  line-height: 1.6;
}

/* Responsive */
@media (max-width: 968px) {
  .payment-grid {
    grid-template-columns: 1fr;
  }

  .gateway-item {
    flex-direction: column;
  }

  .gateway-logo {
    width: 100%;
  }
}
</style>
