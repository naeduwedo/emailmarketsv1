export default {
  nav: {
    home: 'Home',
    features: 'Features',
    docs: 'Docs',
    customerService: 'Smart Support',
    login: 'Login',
    register: 'Register',
    logout: 'Logout',
    github: 'GitHub'
  },
  home: {
    hero: {
      badge: 'v1.0.0 Released',
      title: 'Build Next-Gen',
      titleHighlight: 'AI-Powered',
      titleSuffix: 'Content Management System',
      subtitle: 'Enterprise-grade Go CMS framework based on CloudWeGo Hertz.',
      subtitle2: 'Integrated with AI intelligence, Web3 payments, and exchange APIs to empower your business.',
      start: 'Get Started',
      docs: 'Read Docs',
      stats: {
        go: 'Go Language',
        mit: 'MIT License',
        ai: 'Native AI'
      }
    },
    highlights: {
      title: 'Innovation Highlights',
      subtitle: 'Cutting-edge technology for exceptional experience',
      ai: {
        title: 'AI-Powered',
        desc: 'Built-in multi-model AI capabilities for intelligent content generation, auto-summarization, smart tagging, and recommendations, boosting content creation and management efficiency.'
      },
      web3: {
        title: 'Web3 Native',
        desc: 'Support wallet login, NFT content verification, on-chain data sync. Easily build decentralized content platforms and embrace the future internet.'
      },
      exchange: {
        title: 'Exchange Integration',
        desc: 'Built-in mainstream exchange API support for market display, asset management, and automated content-driven trading scenarios.'
      }
    },
    features: {
      title: 'Powerful Features',
      subtitle: 'Complete solution for modern web applications',
      items: {
        performance: {
          title: 'High Performance',
          desc: 'Based on CloudWeGo Hertz framework, providing excellent concurrency and low latency response'
        },
        ai: {
          title: 'AI Integration',
          desc: 'Built-in multiple AI model support for easy intelligent content generation and analysis'
        },
        cms: {
          title: 'Complete CMS',
          desc: 'Articles, categories, tags, media management and more out-of-the-box'
        },
        cron: {
          title: 'Task Scheduling',
          desc: 'Powerful Cron scheduling system with concurrent execution and task statistics'
        },
        queue: {
          title: 'Queue System',
          desc: 'Support Redis and memory drivers with delayed tasks and retry mechanisms'
        },
        security: {
          title: 'Secure & Reliable',
          desc: 'JWT authentication, permission management, rate limiting for comprehensive security'
        }
      }
    },
    systemComponents: {
      title: 'Enterprise Components',
      subtitle: 'Production-ready components ready to use',
      items: {
        event: {
          title: 'Event System',
          desc: 'Flexible event-driven architecture with sync/async listeners',
          features: ['Sync/Async Listeners', 'Priority Support', 'Event Analytics', '8 Predefined Events']
        },
        rateLimit: {
          title: 'Rate Limiting',
          desc: 'Multiple algorithm protection against API abuse',
          features: ['Token Bucket', 'Sliding Window', 'Fixed Window', 'Global/IP Limiting']
        },
        health: {
          title: 'Health Check',
          desc: 'Complete health check system with native K8s support',
          features: ['Database Check', 'Redis Check', 'Memory Monitor', 'Disk Space Check']
        },
        mail: {
          title: 'Email System',
          desc: 'Support SMTP, templates, and bulk sending',
          features: ['SMTP Sending', 'HTML Templates', 'Bulk Sending', 'Async Queue']
        },
        storage: {
          title: 'Storage System',
          desc: 'Local and cloud storage (OSS/S3) support',
          features: ['Local Storage', 'Cloud Storage', 'File Management', 'Auto Sharding']
        },
        session: {
          title: 'Session Management',
          desc: 'Redis/memory storage session management',
          features: ['Redis Storage', 'Memory Storage', 'Session Middleware', 'Auto Expiry']
        },
        multiMail: {
          title: 'Multi-Mail Servers',
          desc: 'Auto failover, load balancing, health checks',
          features: ['Auto Failover', 'Round-Robin/Priority/Weighted', 'Smart Ban Detection', 'Bulk Optimization']
        },
        payment: {
          title: 'Payment Gateways',
          desc: 'Stripe, PayPal, MoonPay, Coinbase',
          features: ['Stripe Payments', 'PayPal Payments', 'Crypto Purchase', 'Webhook Notifications']
        },
        kucoin: {
          title: 'KuCoin Exchange',
          desc: 'Complete order management and market data support',
          features: ['Limit/Market/Stop Orders', 'Account Balance', 'Real-time Market Data', 'K-Line/Order Book']
        }
      }
    },
    smartCustomerService: {
      badge: 'New Feature',
      title: 'Smart Customer Service',
      subtitle: 'AI and RAG-powered intelligent support with multi-turn conversations, knowledge base retrieval, and smart agent handover',
      features: {
        rag: {
          title: 'RAG Enhancement',
          desc: 'Intelligent answers based on knowledge base'
        },
        multiTurn: {
          title: 'Multi-Turn Dialog',
          desc: 'Contextual understanding and memory'
        },
        confidence: {
          title: 'Confidence Assessment',
          desc: 'Intelligent answer credibility evaluation'
        },
        handover: {
          title: 'Smart Handover',
          desc: 'Auto transfer on low confidence'
        }
      },
    demo: {
      agentName: 'AI Assistant',
      online: 'Online',
      userMessage: 'How to use product A features?',
      assistantMessage1: 'Product A usage:',
      step1: 'Open the app and log in',
      step2: 'Go to settings page',
      step3: 'Select product A to configure',
      confidence: 'Confidence',
      sources: 'Source: Product A User Guide'
    },
    tryIt: 'Try Smart Support',
    viewDocs: 'View Docs'
  },
    paymentExchange: {
      title: 'Payment & Exchange Integration',
      subtitle: 'Complete payment gateways and exchange support, one-stop financial solution',
      paymentGateway: 'Payment Gateways',
      exchange: 'Exchange Integration',
      stripe: {
        title: 'Global Payment Platform',
        desc: 'Support credit cards, Alipay, WeChat Pay and more',
        features: ['Payment Intent', 'Webhook', '3D Secure']
      },
      paypal: {
        title: 'Most Popular Online Payment',
        desc: 'Simple and fast experience for global buyers',
        features: ['Smart Buttons', 'Subscription Payments', 'Refund Processing']
      },
      moonpay: {
        title: 'Crypto On-Ramp Service',
        desc: 'Buy 80+ cryptocurrencies with fiat transfer',
        features: ['Widget', 'Real-time Quotes', 'KYC']
      },
      coinbase: {
        title: 'Crypto Payment & Trading',
        desc: 'Payment Link and Trade API dual support',
        features: ['Payment Link', 'Trade API', 'JWT Authentication']
      },
      kucoin: {
        badge: 'Full Support',
        features: [
          'Order Management - Create, query, cancel orders',
          'Account Management - Balance query, account sync',
          'Market Data - Ticker, order book, K-line',
          'Order Types - Limit, market, stop orders',
          'HMAC SHA256 Signature Authentication',
          'Sandbox/Production Environment Support'
        ],
        demoTitle: 'Code Example'
      }
    },
    stats: {
      cli: 'CLI Commands',
      core: 'Core Systems',
      payment: 'Payment Gateways',
      coverage: 'Test Coverage'
    },
    cta: {
      title: 'Ready to Start?',
      subtitle: 'Build your next project with AideCMS',
      github: 'View GitHub',
      docs: 'Read Docs'
    }
  },
  features: {
    title: 'Features',
    subtitle: 'Explore AideCMS powerful features'
  },
  docs: {
    title: 'Documentation',
    subtitle: 'Quick start, API docs, and best practices'
  },
  footer: {
    description: 'Enterprise Go CMS Framework\nHigh-performance solution based on CloudWeGo Hertz',
    product: 'Product',
    features: 'Features',
    docs: 'Docs',
    releases: 'Releases',
    quickStart: 'Quick Start',
    resources: 'Resources',
    apiDocs: 'API Docs',
    examples: 'Examples',
    issues: 'Issues',
    discussions: 'Discussions',
    about: 'About',
    github: 'GitHub',
    license: 'License',
    contributors: 'Contributors',
    copyright: '© 2025 AideCMS. All rights reserved.',
    builtWith: 'Built with ❤️ using CloudWeGo Hertz & Go'
  },
  auth: {
    login: {
      title: 'Login',
      email: 'Email',
      password: 'Password',
      rememberMe: 'Remember me',
      forgotPassword: 'Forgot password?',
      submit: 'Login',
      noAccount: "Don't have an account?",
      register: 'Register now'
    },
    register: {
      title: 'Register',
      email: 'Email',
      password: 'Password',
      confirmPassword: 'Confirm Password',
      agreeTerms: 'I have read and agree to the',
      terms: 'Terms of Service',
      submit: 'Register',
      hasAccount: 'Already have an account?',
      login: 'Login now'
    },
    profile: {
      title: 'Profile',
      displayName: 'Display Name',
      email: 'Email',
      avatar: 'Avatar',
      update: 'Update Profile',
      logout: 'Logout'
    }
  },
  language: {
    switch: 'Switch Language',
    translate: 'Translate Page',
    translating: 'Translating',
    translated: 'Translated'
  }
}
