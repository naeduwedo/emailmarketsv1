export default {
  nav: {
    home: '首页',
    features: '功能特性',
    docs: '文档',
    customerService: '智能客服',
    login: '登录',
    register: '注册',
    logout: '退出登录',
    github: 'GitHub'
  },
  home: {
    hero: {
      badge: 'v1.0.0 正式发布',
      title: '构建下一代',
      titleHighlight: 'AI 驱动',
      titleSuffix: '内容管理系统',
      subtitle: '基于 CloudWeGo Hertz 的企业级 Go CMS 平台框架。',
      subtitle2: '融合 AI 智能、Web3 支付与交易所集成，为您的业务赋能。',
      start: '开始使用',
      docs: '阅读文档',
      stats: {
        go: 'Go 语言',
        mit: '开源协议',
        ai: '原生驱动'
      }
    },
    highlights: {
      title: '创新亮点',
      subtitle: '融合前沿技术，打造极致体验',
      ai: {
        title: 'AI 智能驱动',
        desc: '内置多模型 AI 能力，支持智能内容生成、自动摘要、智能标签、智能推荐等，助力内容创作与管理效率飞跃。'
      },
      web3: {
        title: 'Web3 原生集成',
        desc: '支持钱包登录、NFT 内容确权、链上数据同步，轻松打造去中心化内容平台，拥抱未来互联网。'
      },
      exchange: {
        title: '交易所级集成',
        desc: '内置主流交易所 API 对接，支持行情展示、资产管理、自动化内容驱动交易等创新场景。'
      }
    },
    features: {
      title: '强大的功能特性',
      subtitle: '为现代 Web 应用提供完整的解决方案',
      items: {
        performance: {
          title: '高性能架构',
          desc: '基于 CloudWeGo Hertz 框架，提供出色的并发性能和低延迟响应'
        },
        ai: {
          title: 'AI 智能集成',
          desc: '内置多种 AI 模型支持，轻松实现智能内容生成和分析'
        },
        cms: {
          title: '完整 CMS 系统',
          desc: '文章、分类、标签、媒体管理等核心功能开箱即用'
        },
        cron: {
          title: '任务调度',
          desc: '强大的 Cron 调度系统，支持并发执行和任务统计'
        },
        queue: {
          title: '队列系统',
          desc: '支持 Redis 和内存驱动，提供延迟任务和失败重试机制'
        },
        security: {
          title: '安全可靠',
          desc: 'JWT 认证、权限管理、限流保护，全方位保障系统安全'
        }
      }
    },
    systemComponents: {
      title: '企业级系统组件',
      subtitle: '完整的生产就绪组件,开箱即用',
      items: {
        event: {
          title: '事件系统',
          desc: '灵活的事件驱动架构，支持同步/异步监听',
          features: ['同步/异步监听', '优先级支持', '事件统计分析', '8种预定义事件']
        },
        rateLimit: {
          title: '限流系统',
          desc: '多种算法的限流保护，API 免受滥用',
          features: ['Token Bucket', 'Sliding Window', 'Fixed Window', '全局/IP限流']
        },
        health: {
          title: '健康检查',
          desc: '完整的健康检查系统，K8s 原生支持',
          features: ['数据库检查', 'Redis检查', '内存监控', '磁盘空间检查']
        },
        mail: {
          title: '邮件系统',
          desc: '支持 SMTP、模板邮件、批量发送',
          features: ['SMTP 发送', 'HTML 模板', '批量发送', '异步队列']
        },
        storage: {
          title: '存储系统',
          desc: '本地存储、云存储(OSS/S3)支持',
          features: ['本地存储', '云存储集成', '文件管理', '自动分片']
        },
        session: {
          title: '会话管理',
          desc: 'Redis/内存存储的会话管理',
          features: ['Redis 存储', '内存存储', '会话中间件', '自动过期']
        },
        multiMail: {
          title: '多邮件服务器',
          desc: '自动故障切换、负载均衡、健康检查',
          features: ['自动故障切换', '轮询/优先级/权重模式', '智能封禁检测', '批量发送优化']
        },
        payment: {
          title: '支付网关',
          desc: 'Stripe、PayPal、MoonPay、Coinbase',
          features: ['Stripe 支付', 'PayPal 支付', '加密货币购买', 'Webhook 通知']
        },
        kucoin: {
          title: 'KuCoin 交易所',
          desc: '完整订单管理和市场数据支持',
          features: ['限价/市价/止损单', '账户余额管理', '实时市场数据', 'K线/订单簿']
        }
      }
    },
    smartCustomerService: {
      badge: '新功能',
      title: '智能客服系统',
      subtitle: '基于 AI 和 RAG 技术的智能客服,支持多轮对话、知识库检索和智能转人工',
      features: {
        rag: {
          title: 'RAG 检索增强',
          desc: '基于知识库的智能回答'
        },
        multiTurn: {
          title: '多轮对话',
          desc: '上下文智能理解与记忆'
        },
        confidence: {
          title: '置信度评估',
          desc: '智能判断回答可信度'
        },
        handover: {
          title: '智能转人工',
          desc: '低置信度时自动转接'
        }
      },
    demo: {
      agentName: 'AI 智能助手',
      online: '在线',
      userMessage: '如何使用产品A的功能？',
      assistantMessage1: '产品A的使用方法如下：',
      step1: '打开应用并登录',
      step2: '进入设置页面',
      step3: '选择产品A进行配置',
      confidence: '置信度',
      sources: '来源: 产品A使用指南'
    },
    tryIt: '体验智能客服',
    viewDocs: '查看文档'
  },
    paymentExchange: {
      title: '支付与交易所集成',
      subtitle: '完善的支付网关和交易所支持，一站式金融解决方案',
      paymentGateway: '支付网关',
      exchange: '交易所集成',
      stripe: {
        title: '全球领先的支付处理平台',
        desc: '支持信用卡、Alipay、WeChat Pay 等多种支付方式',
        features: ['Payment Intent', 'Webhook', '3D Secure']
      },
      paypal: {
        title: '最受欢迎的在线支付',
        desc: '简单快速的用户体验，支持全球买家',
        features: ['Smart Buttons', '订阅支付', '退款处理']
      },
      moonpay: {
        title: '加密货币入金服务',
        desc: '80+ 种加密货币购买，支持法币转账',
        features: ['Widget', '实时报价', 'KYC']
      },
      coinbase: {
        title: '加密货币支付和交易',
        desc: 'Payment Link 和 Trade API 双重支持',
        features: ['Payment Link', 'Trade API', 'JWT 认证']
      },
      kucoin: {
        badge: '完整支持',
        features: [
          '订单管理 - 创建、查询、取消订单',
          '账户管理 - 余额查询、账户同步',
          '市场数据 - Ticker、订单簿、K线',
          '订单类型 - 限价单、市价单、止损单',
          'HMAC SHA256 签名认证',
          '沙盒/生产环境支持'
        ],
        demoTitle: '代码示例'
      }
    },
    stats: {
      cli: 'CLI 命令',
      core: '核心系统',
      payment: '支付网关',
      coverage: '测试覆盖'
    },
    cta: {
      title: '准备好开始了吗？',
      subtitle: '立即使用 AideCMS 构建您的下一个项目',
      github: '查看 GitHub',
      docs: '阅读文档'
    }
  },
  footer: {
    description: '企业级 Go CMS 平台框架\n基于 CloudWeGo Hertz 的高性能解决方案',
    product: '产品',
    features: '功能特性',
    docs: '文档',
    releases: '版本发布',
    quickStart: '快速开始',
    resources: '资源',
    apiDocs: 'API 文档',
    examples: '示例代码',
    issues: '问题反馈',
    discussions: '社区讨论',
    about: '关于',
    github: 'GitHub',
    license: '开源协议',
    contributors: '贡献者',
    copyright: '© 2025 AideCMS. All rights reserved.',
    builtWith: 'Built with ❤️ using CloudWeGo Hertz & Go'
  },
  auth: {
    login: {
      title: '登录',
      email: '邮箱',
      password: '密码',
      rememberMe: '记住我',
      forgotPassword: '忘记密码?',
      submit: '登录',
      noAccount: '没有账号?',
      register: '立即注册'
    },
    register: {
      title: '注册',
      firstName: '名字',
      lastName: '姓氏',
      email: '邮箱地址',
      username: '用户名',
      password: '密码',
      confirmPassword: '确认密码',
      acceptTerms: '我同意',
      termsOfService: '服务条款',
      privacyPolicy: '隐私政策',
      submit: '注册',
      hasAccount: '已有账户?',
      login: '立即登录',
      registerWithGoogle: '使用 Google 注册',
      registerWithGithub: '使用 GitHub 注册'
    },
    profile: {
      title: '个人资料',
      displayName: '显示名称',
      email: '邮箱',
      avatar: '头像',
      update: '更新资料',
      logout: '退出登录'
    }
  },
  features: {
    title: '功能特性',
    subtitle: '全面了解 AideCMS 提供的强大功能',
    comparison: {
      title: '为什么选择 AideCMS？',
      subtitle: '与传统框架的对比',
      feature: '特性',
      aidecms: 'AideCMS',
      traditional: '传统框架'
    }
  },
  docs: {
    title: '开发文档',
    subtitle: '快速开始使用 AideCMS',
    quickStart: {
      title: '快速开始',
      install: '安装',
      installDesc: '使用 Go modules 安装 AideCMS：',
      createProject: '创建项目',
      createProjectDesc: '创建一个新的 Go 项目并初始化：',
      basicExample: '基础示例',
      basicExampleDesc: '创建 main.go 文件：'
    },
    coreFeatures: {
      title: '核心功能',
      ai: {
        title: 'AI 智能集成',
        desc: 'AideCMS 集成了 CloudWeGo Eino 框架，提供统一的 AI 接口，支持多种主流大模型。',
        features: {
          title: '核心特性',
          item1: '支持 OpenAI, Anthropic, 豆包, 通义千问等多种模型',
          item2: '统一的 AI 客户端接口',
          item3: '支持流式响应 (SSE)',
          item4: '对话上下文管理'
        },
        usage: {
          title: '使用示例'
        }
      },
      web3: {
        title: 'Web3 区块链集成',
        desc: '支持 Bitcoin, Ethereum, BSC 和 Solana 四大主流区块链网络。',
        features: {
          title: '功能支持',
          item1: '多链地址余额查询',
          item2: '交易信息查询',
          item3: '区块高度查询',
          item4: '智能合约交互 (Ethereum/BSC)'
        },
        usage: {
          title: '使用示例'
        }
      },
      exchange: {
        title: '交易所集成',
        desc: '内置 Coinbase, KuCoin, Hyperliquid 等主流交易所 API 对接。',
        features: {
          title: '功能支持',
          item1: '账户余额查询',
          item2: '实时行情获取',
          item3: '多交易所价格比较',
          item4: '自动化交易支持'
        },
        usage: {
          title: '使用示例'
        }
      }
    },
    systemComponents: {
      title: '系统组件',
      taskSchedule: {
        title: '任务调度',
        desc: '强大的 Cron 调度系统，支持 Cron 表达式和链式调用。',
        usage: {
          title: '使用示例'
        }
      },
      queueSystem: {
        title: '队列系统',
        desc: '支持 Redis 和内存驱动的消息队列，处理异步任务。',
        usage: {
          title: '使用示例'
        }
      },
      eventSystem: {
        title: '事件系统',
        desc: '强大的事件驱动架构,支持同步/异步事件监听。',
        features: {
          title: '核心特性',
          item1: '同步监听器 - 阻塞执行',
          item2: '异步监听器 - Worker Pool 并发',
          item3: '优先级支持 - 1-10 级别',
          item4: '预定义事件 - 8 种常用事件',
          item5: '自定义事件 - 灵活扩展'
        },
        usage: {
          title: '使用示例'
        }
      },
      rateLimit: {
        title: '限流系统',
        desc: '支持多种算法的限流系统,保护 API 免受滥用。',
        features: {
          title: '支持的算法',
          item1: 'Token Bucket (令牌桶) - 适合平滑限流',
          item2: 'Sliding Window (滑动窗口) - 精确的速率控制',
          item3: 'Fixed Window (固定窗口) - 简单高效'
        },
        usage: {
          title: '使用示例',
          middleware: '中间件使用'
        }
      },
      healthCheck: {
        title: '健康检查',
        desc: '完整的健康检查系统,支持 Kubernetes 集成。',
        features: {
          title: '内置检查器',
          item1: 'Database Checker - 数据库连接检查',
          item2: 'Redis Checker - Redis 连接检查',
          item3: 'Memory Checker - 内存使用监控',
          item4: 'Disk Checker - 磁盘空间监控',
          item5: 'HTTP Checker - 外部服务检查'
        },
        usage: {
          title: '使用示例',
          httpEndpoint: 'HTTP 端点'
        }
      }
    },
    apiReference: {
      title: 'API 开发',
      desc: '基于 Hertz 框架的强大 API 开发支持。',
      routeDefinition: {
        title: '路由定义'
      },
      requestValidation: {
        title: '请求验证'
      },
      middleware: {
        title: '中间件'
      }
    },
    cssApi: {
      title: '智能客服 API',
      desc: '基于 AI 的智能客服系统,支持 RAG 检索和多轮对话。',
      features: {
        title: '核心功能',
        item1: 'RAG 检索增强生成',
        item2: '多轮对话上下文管理',
        item3: '置信度评估',
        item4: '智能转人工',
        item5: 'WebSocket 实时通讯'
      },
      apiEndpoint: {
        title: 'API 端点'
      },
      responseFormat: {
        title: '响应格式'
      },
      config: {
        title: '配置项'
      }
    },
    database: {
      title: '数据库',
      desc: '支持 MySQL、PostgreSQL、SQLite 多种数据库。',
      modelDefinition: {
        title: '模型定义'
      },
      queryOperations: {
        title: '查询操作'
      }
    },
    mailSystem: {
      title: '邮件系统',
      desc: '支持 SMTP、模板邮件、批量发送和异步队列。',
      sendSimpleMail: {
        title: '发送简单邮件'
      },
      templateMail: {
        title: '模板邮件'
      },
      config: {
        title: '配置项'
      }
    },
    storageSystem: {
      title: '存储系统',
      desc: '支持本地存储、云存储(OSS/S3)、文件上传和管理。',
      fileUpload: {
        title: '文件上传'
      },
      fileManagement: {
        title: '文件管理'
      },
      config: {
        title: '配置项'
      }
    },
    sessionSystem: {
      title: '会话管理',
      desc: '支持 Redis 和内存存储的会话管理系统。',
      sessionMiddleware: {
        title: '会话中间件'
      },
      sessionOperations: {
        title: '会话操作'
      },
      config: {
        title: '配置项'
      }
    },
    multiMail: {
      title: '多邮件服务器',
      desc: '支持多邮件服务器配置，提供自动故障切换、负载均衡和健康检查功能。',
      features: {
        title: '核心特性',
        item1: '自动故障切换 - 当服务器不可用时自动切换',
        item2: '负载均衡 - 支持轮询、优先级、权重模式',
        item3: '健康检查 - 实时监控服务器状态',
        item4: '智能封禁检测 - 自动识别限流和封禁',
        item5: '批量发送优化 - 群发自动分配到多服务器'
      },
      configExample: {
        title: '配置示例'
      },
      apiEndpoint: {
        title: 'API 端点'
      },
      usageExample: {
        title: '使用示例'
      }
    },
    paymentGateways: {
      title: '支付网关集成',
      desc: '集成多种主流支付网关，包括 Stripe、PayPal、MoonPay、Coinbase Commerce 等。',
      gateways: {
        title: '支持的支付网关',
        stripe: 'Stripe - 全球领先的在线支付处理平台',
        paypal: 'PayPal - 最受欢迎的在线支付解决方案',
        moonpay: 'MoonPay - 加密货币购买服务',
        coinbase: 'Coinbase Commerce - 加密货币支付和交易'
      },
      stripeIntegration: {
        title: 'Stripe 集成'
      },
      stripeApi: {
        title: 'Stripe API'
      },
      paypalIntegration: {
        title: 'PayPal 集成'
      },
      paypalApi: {
        title: 'PayPal API'
      },
      moonpayIntegration: {
        title: 'MoonPay 集成（加密货币）'
      },
      moonpayApi: {
        title: 'MoonPay API'
      },
      coinbaseIntegration: {
        title: 'Coinbase Commerce 集成'
      },
      coinbaseApi: {
        title: 'Coinbase API'
      },
      usageExample: {
        title: '使用示例'
      }
    },
    kucoin: {
      title: 'KuCoin 交易所集成',
      desc: '完整的 KuCoin 交易所功能支持，包括订单管理、账户查询和市场数据获取。',
      coreFeatures: {
        title: '核心功能',
        item1: '订单管理 - 创建、查询、取消订单',
        item2: '账户管理 - 查询余额、同步账户',
        item3: '市场数据 - Ticker、订单簿、K线、成交记录',
        item4: '余额快照 - 创建历史余额快照',
        item5: 'HMAC SHA256 签名认证',
        item6: '沙盒/生产环境支持'
      },
      configExample: {
        title: '配置示例'
      },
      marketDataApi: {
        title: '市场数据 API'
      },
      accountManagementApi: {
        title: '账户管理 API'
      },
      orderManagementApi: {
        title: '订单管理 API'
      },
      usageExample: {
        title: '使用示例'
      },
      orderTypes: {
        title: '订单类型说明',
        limit: 'limit - 限价单，指定价格',
        market: 'market - 市价单，按当前市场价格成交',
        stop: 'stop - 止损单，触发后变为市价单'
      },
      orderValidity: {
        title: '订单有效期 (TimeInForce)',
        gtc: 'GTC - Good Till Canceled，取消前有效',
        ioc: 'IOC - Immediate or Cancel，立即成交或取消',
        fok: 'FOK - Fill or Kill，全部成交或取消'
      }
    }
  },
  language: {
    switch: '切换语言',
    translate: '页面翻译',
    translating: '翻译中',
    translated: '已翻译'
  }
}
