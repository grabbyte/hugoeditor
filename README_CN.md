# Hugo 管理器

一个功能强大的基于Web的Hugo静态网站管理系统，使用Go和Bootstrap 5构建。

[中文文档](README_CN.md) | [English](README.md)

## 功能特性

### 📝 内容管理
- **文件管理**：浏览、编辑和管理Hugo内容文件，支持语法高亮
- **文章编辑器**：独立的编辑页面，支持Markdown和前置属性编辑
- **创建新文章**：快速创建文章，支持自定义模板
- **文件操作**：上传、删除、重命名和组织内容文件

### 🖼️ 静态文件管理
- **完整静态目录管理**：查看和管理Hugo static目录下的所有文件
- **图片预览**：大图预览功能，支持缩放查看
- **文件类型支持**：支持图片、CSS、JS、HTML、文档等多种文件类型
- **文件下载**：一键下载任意类型的文件
- **目录导航**：多层级目录支持，树形结构浏览
- **文件统计**：实时统计文件数量和磁盘使用情况


## 截图展示

### 文件管理
![文件管理](docs/images/file-management.png)

### 静态文件管理
![静态文件](docs/images/static-files.png)

## 安装说明

### 系统要求
- Go 1.19 或更高版本
- Hugo（用于站点生成）
- 部署服务器SSH访问权限（可选）

### 快速开始

1. **克隆仓库**
   ```bash
   git clone https://github.com/grabbyte/hugomanager.git
   cd hugomanager
   ```

2. **安装依赖**
   ```bash
   go mod download
   ```

3. **配置Hugo项目路径**
   - 编辑 `config.json` 或使用Web界面
   - 设置你的Hugo项目根目录路径

4. **运行应用程序**
   ```bash
   go run main.go
   ```

5. **访问Web界面**
   - 打开浏览器访问：`http://localhost:8080`
   - 在设置页面配置你的Hugo项目路径

### 配置说明

应用程序使用 `config.json` 文件进行配置：

```json
{
  "hugo_project_path": "/path/to/your/hugo/project",
  "ssh": {
    "host": "your-server.com",
    "port": 22,
    "username": "your-username",
    "remote_path": "/var/www/html"
  }
}
```

## 使用指南

### 管理内容
1. 导航到**文件管理**浏览你的Hugo内容
2. 点击任意文件在编辑器中打开
3. 使用**新建文章**按钮创建新文章
4. 使用**回收站**功能安全删除文章

### 管理静态文件
1. 进入**静态文件**管理图片、CSS、JS和其他资源
2. 点击图片进行大图预览，支持缩放功能
3. 使用拖放或上传按钮添加新文件
4. 创建文件夹来组织你的静态文件
5. 一键下载任意文件

### 部署站点
1. 在**部署管理**中配置SSH设置
2. 使用**测试连接**按钮验证连接
3. 使用**构建**在本地生成Hugo站点
4. 使用**部署**上传到服务器
5. 使用**一键部署**实现构建+部署一步完成

### 文件统计
- 查看实时文件数量和磁盘使用情况
- 监控静态文件存储消耗
- 单独跟踪图片文件和其他资源

## API接口

### 内容管理
- `GET /api/files?path=<path>` - 列出目录中的文件
- `GET /api/file-content?path=<path>` - 获取文件内容
- `POST /api/save-file` - 保存文件内容
- `POST /api/create-article` - 创建新文章

### 静态文件管理
- `GET /api/images?path=<path>` - 列出静态文件
- `GET /api/image-stats` - 获取文件统计信息
- `POST /api/upload-image` - 上传文件
- `POST /api/delete-image` - 删除文件
- `GET /static/*filepath` - 提供静态文件服务

### 部署管理
- `GET /api/ssh-config` - 获取SSH配置
- `POST /api/ssh-config` - 更新SSH配置
- `POST /api/test-ssh` - 测试SSH连接
- `POST /api/build-hugo` - 构建Hugo站点
- `POST /api/deploy` - 部署到服务器
- `POST /api/build-and-deploy` - 构建并部署

## 开发说明

### 项目架构

Hugo Manager 采用清晰的 **MVC (模型-视图-控制器)** 架构模式：

```
hugo-editor-go/
├── main.go                   # 应用程序入口和服务器初始化
├── config.json              # 配置文件（自动生成）
├── go.mod                    # Go模块依赖管理
│
├── router/                   # 🛣️ 路由层
│   └── router.go            # 中央路由定义和中间件设置
│
├── controller/               # 🎮 控制器层（HTTP处理器）
│   ├── article.go           # 博客内容管理（1578行 - 需重构）
│   ├── collections.go       # 工具/Wiki/书籍管理（1483行）
│   ├── deploy.go            # SSH部署，原生Go实现
│   ├── files.go             # 文件系统操作和内容编辑
│   ├── images.go            # 静态文件和图片管理
│   ├── hugo_config.go       # Hugo TOML配置编辑器
│   ├── settings.go          # 系统设置和配置UI
│   ├── category_api.go      # 分类管理API
│   ├── i18n.go              # 国际化控制器
│   ├── home.go              # 仪表板和统计
│   └── trash.go             # 回收站功能
│
├── utils/                    # 🔧 工具层（业务逻辑和工具）
│   ├── ssh.go               # 原生SSH实现（无外部依赖）
│   ├── yaml_parser.go       # YAML/Front Matter解析工具
│   ├── i18n.go              # 国际化引擎（1798行）
│   ├── markdown.go          # Markdown处理和front matter处理
│   ├── security.go          # 安全工具和验证
│   ├── filename.go          # 文件编码和命名工具
│   ├── backup.go            # 备份和恢复操作
│   ├── cache.go             # 缓存机制
│   ├── monitor.go           # 系统监控和指标
│   └── websocket.go         # 实时通讯
│
├── config/                   # ⚙️ 配置层
│   └── config.go            # 配置管理，支持AES加密
│
├── view/                     # 🎨 视图层（模板）
│   ├── layout/              # 通用布局（头部、尾部、基础）
│   ├── home/                # 仪表板模板
│   ├── article/             # 博客管理UI
│   ├── files/               # 文件管理界面
│   ├── images/              # 静态文件管理UI
│   ├── deploy/              # 部署界面
│   ├── settings/            # 配置UI
│   ├── tools/               # 工具管理
│   ├── wiki/                # Wiki系统
│   ├── books/               # 书籍收藏
│   ├── ai/                  # AI资源
│   └── trash/               # 回收站UI
│
├── static/                   # 📦 静态资源
│   ├── css/                 # 样式表（Bootstrap 5 + 自定义）
│   ├── js/                  # JavaScript（jQuery + 自定义模块）
│   └── uploads/             # 用户上传文件
│
├── translations/             # 🌍 国际化
│   ├── en-US.json           # 英文翻译
│   ├── zh-CN.json           # 简体中文
│   ├── zh-TW.json           # 繁体中文
│   ├── ja-JP.json           # 日语
│   ├── ko-KR.json           # 韩语
│   └── ru-RU.json           # 俄语
│
└── public/                   # 📤 Hugo生成输出
    └── （Hugo构建产物）
```

### 架构亮点

**🏗️ 层次分离：**
- **入口层**：`main.go` → `router.go` → 路由分发
- **控制层**：`controller/` 处理HTTP请求和响应
- **服务层**：`utils/` 提供业务逻辑和工具函数
- **配置层**：`config/` 管理设置和加密
- **视图层**：`view/` Go模板 + Bootstrap 5 UI

**🔐 安全特性：**
- 敏感凭据的AES-GCM加密
- 输入验证和路径清理
- CSRF保护中间件
- 安全的SSH密钥管理

**🌍 国际化支持：**
- 6种语言支持，自动浏览器检测
- 模板函数集成：`{{ i18n "key" }}`
- 运行时语言切换
- 持久化用户偏好

**⚡ 性能特性：**
- 原生SSH实现（无外部依赖）
- 实时WebSocket通讯
- 增量文件同步
- 智能缓存机制

**🧩 模块化设计：**
- 每个控制器处理特定功能
- `utils/` 中的可重用工具函数
- `layout/` 模板继承
- 清晰的关注点分离

### 代码质量现状

**⚠️ 需要改进的地方：**
- 部分文件过长，违反800行规范
- 需要加强输入验证和安全防护
- 函数复杂度需要优化
- 缺乏充分的测试覆盖

**✅ 优秀实现：**
- 清晰的MVC架构
- 完整的国际化支持
- 安全的密码存储
- 遵循Go编码规范

### 生产环境构建

```bash
# 为当前平台构建
go build -o hugo-editor main.go

# 为Linux构建
GOOS=linux GOARCH=amd64 go build -o hugo-editor-linux main.go

# 为Windows构建
GOOS=windows GOARCH=amd64 go build -o hugo-editor.exe main.go
```

## 贡献指南

1. Fork 这个仓库
2. 创建你的功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交你的更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 开启一个 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 技术支持

如果你遇到任何问题或有疑问：
1. 查看 [Issues](https://github.com/grabbyte/hugomanager/issues) 页面
2. 如果你的问题尚未报告，创建新的issue
3. 提供详细的设置信息和问题描述

## 更新日志

### v1.0.0 (最新版本)
- ✅ 完整的静态文件管理系统
- ✅ 大图预览功能，支持下载
- ✅ 文件统计和磁盘使用监控
- ✅ 多层级目录导航
- ✅ 统一的响应式UI设计
- ✅ SSH部署与构建集成
- ✅ 回收站功能
- ✅ 实时文件操作

## 主要功能亮点

### 🎯 核心特性
- **完整的Hugo项目管理**：从内容创建到部署的全流程管理
- **直观的用户界面**：现代化的Bootstrap 5设计，操作简单直观
- **实时文件操作**：支持拖放上传、大图预览、一键下载
- **智能文件统计**：实时监控文件数量、类型分布和存储使用情况
- **安全的部署系统**：SSH密钥和密码认证，支持自动化部署流程

### 📊 统计功能
- **总文件数统计**：显示static目录下所有文件数量
- **存储容量监控**：实时显示文件占用的磁盘空间大小
- **图片文件专项统计**：单独统计图片文件的数量和容量
- **文件类型分析**：按文件扩展名统计不同类型文件的分布

### 🔧 技术特点
- **Go语言后端**：高性能的HTTP服务器，支持并发处理
- **Gin框架**：轻量级Web框架，快速响应用户请求
- **Bootstrap 5前端**：现代化响应式设计，兼容各种设备
- **模板引擎**：Go HTML模板，支持动态内容渲染
- **文件系统操作**：安全的文件读写和目录遍历
- **SSH集成**：支持远程服务器连接和文件同步

## 致谢

- [Hugo](https://gohugo.io/) - 世界上最快的网站构建框架
- [Gin](https://gin-gonic.com/) - 用Go编写的HTTP web框架
- [Bootstrap 5](https://getbootstrap.com/) - 强大的前端工具包
- [Bootstrap Icons](https://icons.getbootstrap.com/) - 官方图标库

---

由 Hugo Manager 团队用 ❤️ 制作