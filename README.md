# 网易云音乐 NCM 解密工具

> **版权声明与致谢**  
> 本项目基于 [https://github.com/Majjcom/ncmDumper](https://github.com/Majjcom/ncmDumper) 的解密算法开发。  
> 原项目提供了核心的 NCM 文件格式分析和解密逻辑，本项目的 GUI 版本在此基础上进行了功能扩展和界面优化。

---

## 📖 项目简介

**网易云音乐 NCM 解密工具**是一款专为网易云音乐加密格式（.ncm）设计的桌面应用程序。它能够将加密的 NCM 文件还原为标准的 MP3/FLAC 音频文件，并支持自动复制同名歌词文件。

### 主要特点

- 🎯 **图形化界面**：基于 Wails + Vue 3 构建的现代化 GUI
- 🚀 **零依赖运行**：编译为单个 exe 文件，无需安装任何运行时环境
- 📂 **批量处理**：支持文件选择和目录递归扫描
- 🎵 **歌词同步**：自动检测并复制同名 .lrc 歌词文件
- 🏷️ **元数据保留**：MP3 自动写入歌曲名、歌手、专辑和封面
- ⚡ **高性能**：Go 语言实现，解密速度快

---

## 📸 界面预览

### 主界面

![主界面](1.png)

*简洁直观的操作界面，支持文件选择和目录扫描*

### 解密结果

![解密结果](2.png)

*实时显示解密进度和详细结果统计*

---

## 🔐 核心算法原理

NCM 文件格式是网易云音乐的专有加密格式，其解密过程包含多个步骤：

### 1. 文件头验证

每个 NCM 文件以固定的 8 字节魔数开头：
```
CTENFDAM
```

程序首先读取前 8 字节进行验证，确保文件格式正确。

### 2. 密钥数据解密

密钥数据经过两层加密保护：

#### 第一层：XOR 解密
使用固定密钥 `0x64` 对密钥数据进行逐字节 XOR 运算：
```go
for i := range keyData {
    keyData[i] ^= 0x64
}
```

#### 第二层：AES-ECB 解密
使用预定义的 AES 密钥（hex: `687A4852416D736F356B496E62617857`）进行 ECB 模式解密：
```go
decryptedKey := aesDecryptECB(coreKey, xoredKeyData)
```

#### PKCS7 去填充
解密后的数据需要进行 PKCS7 去填充处理，提取实际的音频解密密钥（跳过前 17 字节）。

### 3. 元数据解密

元数据包含歌曲信息（歌名、歌手、专辑等），经过三层加密：

#### 第一层：XOR 解密
使用密钥 `0x63` 进行 XOR 运算：
```go
for i := range metaData {
    metaData[i] ^= 0x63
}
```

#### 第二层：Base64 解码
跳过前缀 `"163 key(Don't modify):"`（22 字节）后，进行 Base64 解码。

#### 第三层：AES-ECB 解密
使用元数据专用密钥（hex: `2331346C6A6B5F215C5D2630553C2728`）进行 AES-ECB 解密。

#### PKCS7 去填充与 JSON 解析
去填充后跳过 `"music:"` 前缀（6 字节），得到 JSON 格式的元数据。

### 4. 音频数据解密

音频数据使用 **RC4-like 流密码**进行加密：

#### S盒初始化
使用从密钥数据中提取的实际密钥初始化 256 字节的 S盒：
```go
func initRC4KeyBox(keyData []byte) []byte {
    keyBox := make([]byte, 256)
    for i := 0; i < 256; i++ {
        keyBox[i] = byte(i)
    }
    
    var c, lastByte, keyOffset byte
    for i := 0; i < 256; i++ {
        swap := keyBox[i]
        c = swap + lastByte + keyData[keyOffset]
        keyOffset++
        if keyOffset >= len(keyData) {
            keyOffset = 0
        }
        keyBox[i] = keyBox[c]
        keyBox[c] = swap
        lastByte = c
    }
    return keyBox
}
```

#### 数据块解密
对每个音频数据块进行逐字节 XOR 解密：
```go
func decryptAudioChunk(chunk []byte, keyBox []byte) {
    for i := 1; i <= len(chunk); i++ {
        j := byte(i & 0xff)
        idx := (keyBox[j] + keyBox[(keyBox[j]+j)&0xff]) & 0xff
        chunk[i-1] ^= keyBox[idx]
    }
}
```

### 5. 文件结构偏移

在读取音频数据之前，需要跳过以下部分：
- CRC32 校验码：4 字节
- 保留字节：5 字节
- 封面图片长度：4 字节
- 封面图片数据：可变长度

---

## 🏗️ 代码架构

项目采用前后端分离的架构设计：

```
ncmdump-gui/
├── backend/
│   └── ncm/
│       ├── crypto.go      # 加密算法实现（AES、XOR、PKCS7）
│       ├── rc4.go         # RC4 S盒初始化和音频解密
│       └── decrypt.go     # NCM 文件完整解密流程
├── frontend/
│   └── src/
│       ├── App.vue        # 主界面组件
│       ├── main.ts        # Vue 应用入口
│       └── style.css      # 全局样式
├── app.go                 # Wails 应用层（后端接口绑定）
├── main.go                # 程序入口
└── wails.json             # Wails 配置文件
```

### Go 后端核心模块 (`backend/ncm/`)

负责底层解密逻辑的实现：

- **`crypto.go`**：实现 AES-ECB 解密、XOR 运算、PKCS7 去填充等基础加密操作
- **`rc4.go`**：实现 RC4-like S盒初始化和音频数据块解密
- **`decrypt.go`**：整合所有解密步骤，提供完整的 NCM 文件解密接口

### Wails 应用层 (`app.go`)

作为前后端的桥梁，提供以下功能：

- **文件选择**：调用系统对话框选择单个 NCM 文件
- **目录扫描**：递归扫描目录，返回所有 `.ncm` 文件路径
- **批量解密**：调用后端解密器处理文件列表
- **前端绑定**：将 Go 方法暴露给 Vue 前端调用

### Vue 3 前端界面 (`frontend/src/`)

负责用户交互和状态管理：

- **文件管理**：显示已选择的文件列表，支持添加/删除
- **进度显示**：实时更新解密进度和当前处理的文件
- **结果展示**：统计成功/失败数量，显示详细信息
- **状态管理**：使用 Vue 3 Composition API 管理应用状态

---

## ✨ 主要特性

### 1. 单文件分发，零依赖运行
- 编译为单个 `.exe` 文件（约 11 MB）
- 无需安装 Go、Node.js、Python 或其他运行时
- Windows 系统自带 WebView2，开箱即用

### 2. 批量解密与目录扫描
- 支持逐个添加文件
- 支持递归扫描整个目录树
- 自动识别所有 `.ncm` 文件（不区分大小写）
- 智能去重，避免重复处理

### 3. 歌词文件自动复制
- 自动检测同名的 `.lrc` 歌词文件
- 复制到输出目录，保持与音频文件相同的名称
- 可手动开启/关闭此功能

### 4. 现代化 GUI 界面
- 基于 Vue 3 + Wails 构建
- 蓝紫色渐变背景，视觉效果出色
- 实时进度条显示
- 详细的解密结果统计
- 响应式设计，操作流畅

### 5. 完善的错误处理
- 文件格式验证
- 详细的错误提示信息
- 失败文件不影响其他文件的处理
- 清晰的日志记录

---

## 📝 功能使用说明

### 快速开始

1. **启动程序**
   - 双击 `ncmdump-gui.exe` 运行

2. **选择文件**
   - 点击 **"📁 选择 NCM 文件"** 按钮，选择一个或多个 NCM 文件
   - 或点击 **"📂 选择目录"** 按钮，扫描整个目录下的所有 NCM 文件

3. **设置输出目录**
   - 点击 **"浏览..."** 按钮，选择解密后文件的保存位置

4. **配置选项**
   - 勾选 **"自动复制同名 .lrc 歌词文件"**（默认开启）
   - 如有同名歌词文件，将自动复制到输出目录

5. **开始解密**
   - 点击 **"开始解密"** 按钮
   - 等待处理完成，查看解密结果

### 界面功能说明

#### 文件列表区域
- 显示已选择的所有 NCM 文件
- 点击 **"×"** 按钮可移除单个文件
- 点击 **"🗑️ 清空列表"** 可清除所有文件

#### 进度显示
- 解密过程中显示实时进度条
- 显示当前正在处理的文件名

#### 结果展示
- **成功**：绿色卡片，显示音频格式和输出路径
- **失败**：红色卡片，显示错误原因
- **统计**：显示成功/失败数量和歌词复制数量
- 点击 **"🗑️ 清除结果"** 可清空历史记录

### 常见问题

**Q: 为什么解密后的 MP3 文件无法播放？**  
A: 请确认：
1. 原始 NCM 文件未损坏
2. 输出目录有写入权限
3. 检查错误提示信息

**Q: 如何解密整个音乐文件夹？**  
A: 点击"选择目录"按钮，选择包含 NCM 文件的文件夹，程序会自动扫描所有子目录。

**Q: 歌词文件没有复制怎么办？**  
A: 请确认：
1. 歌词文件与 NCM 文件同名（仅扩展名不同）
2. 歌词文件在同一目录下
3. 已勾选"自动复制同名 .lrc 歌词文件"选项

**Q: 可以在 macOS 或 Linux 上使用吗？**  
A: 当前仅提供 Windows 版本。如需跨平台支持，可使用源代码重新编译。

---

## 🛠️ 技术栈

- **后端**：Go 1.26.3
- **前端**：Vue 3.2.37 + TypeScript 4.6.4 + Vite 3.0.7
- **GUI 框架**：Wails v2.12.0
- **Node.js**：v22.14.0
- **npm**：10.9.2
- **加密库**：Go 标准库 `crypto/aes`
- **打包工具**：Wails CLI v2.12.0
- **操作系统**：Windows 10/11 (amd64)

---

## 👨‍💻 开发者指南

本章节详细说明如何从源代码构建和开发本项目。

### 1. 环境准备

在开始之前，请确保您的系统已安装以下工具：

#### 必需工具

| 工具 | 最低版本 | 下载地址 |
|------|---------|----------|
| **Go** | 1.23+ | [https://go.dev/dl/](https://go.dev/dl/) |
| **Node.js** | 16+ | [https://nodejs.org/](https://nodejs.org/) |
| **Wails CLI** | v2.9+ | 见下方安装说明 |
| **Git** | 任意版本 | [https://git-scm.com/](https://git-scm.com/) |

#### 安装 Wails CLI

```bash
# 使用 Go 安装 Wails 命令行工具
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 验证安装
wails version
```

> **提示**：如果下载速度慢，可以配置 Go 代理（见下方注意事项）。

### 2. 获取源代码

```bash
# 克隆仓库
git clone https://github.com/YOUR_USERNAME/ncmdump-gui.git

# 进入项目目录
cd ncmdump-gui
```

### 3. 依赖安装

#### 配置国内镜像源（推荐）

为了加速依赖下载，建议配置国内镜像源：

```bash
# 配置 Go 模块代理
go env -w GOPROXY=https://goproxy.cn,direct

# 配置 npm 镜像源
npm config set registry https://registry.npmmirror.com
```

#### 安装 Go 依赖

```bash
# 初始化并下载 Go 依赖
go mod tidy
```

此命令会：
- 解析 `go.mod` 文件中的依赖
- 下载所有必需的 Go 包
- 生成 `go.sum` 文件用于版本锁定

#### 安装前端依赖

```bash
# 进入前端目录
cd frontend

# 安装 Node.js 依赖
npm install

# 返回项目根目录
cd ..
```

### 4. 开发模式启动

#### 启动热重载开发环境

```bash
# 在项目根目录执行
wails dev
```

此命令会：
1. 编译 Go 后端代码
2. 启动 Vite 开发服务器（前端）
3. 打开应用程序窗口
4. 启用热重载功能（修改代码后自动刷新）

#### 前后端联调流程

**后端开发**：
- 修改 `backend/ncm/*.go` 或 `app.go` 文件
- Wails 会自动重新编译后端
- 应用程序窗口会自动重启

**前端开发**：
- 修改 `frontend/src/*.vue` 或 `*.ts` 文件
- Vite 会实时更新前端界面（无需刷新）
- 可以在浏览器中访问 `http://localhost:34115` 进行调试

**调试技巧**：
- 前端：打开浏览器开发者工具（F12）查看控制台日志
- 后端：在 Go 代码中使用 `fmt.Println()` 输出日志
- 前后端通信：在浏览器控制台调用 `window['go']['main']['App']` 查看可用的 Go 方法

#### 停止开发服务器

按 `Ctrl+C` 即可停止开发服务器。

### 5. 生产环境打包

#### 构建单文件 exe

```bash
# 在项目根目录执行
wails build
```

构建过程：
1. 编译前端代码（生产优化）
2. 编译 Go 后端代码
3. 打包为单个可执行文件

#### 输出文件位置

构建完成后，可执行文件位于：
```
build/bin/ncmdump-gui.exe
```

#### 可选构建参数

```bash
# 启用压缩（减小文件体积约 30-50%）
wails build -compress

# 指定输出平台（交叉编译）
wails build -platform windows/amd64

# 显示详细构建日志
wails build -v
```

#### 文件大小参考

- **未压缩**：约 11 MB
- **压缩后**：约 6-7 MB

### 6. 注意事项

#### WebView2 运行时依赖

Wails 应用需要 Windows WebView2 运行时：

- **Windows 10/11**：系统通常已预装
- **旧版 Windows**：可能需要手动安装
  - 下载地址：[https://developer.microsoft.com/microsoft-edge/webview2/](https://developer.microsoft.com/microsoft-edge/webview2/)
  - 选择"Evergreen Bootstrapper"版本

#### 网络代理配置

如果在国内遇到依赖下载缓慢的问题：

```bash
# Go 代理
go env -w GOPROXY=https://goproxy.cn,direct

# npm 镜像
npm config set registry https://registry.npmmirror.com

# Git 代理（如果需要）
git config --global http.proxy http://127.0.0.1:7890
git config --global https.proxy http://127.0.0.1:7890
```

#### 常见问题

**Q: `wails dev` 启动失败，提示找不到模块？**  
A: 确保已执行 `go mod tidy` 和 `npm install`。

**Q: 前端页面空白或加载失败？**  
A: 检查浏览器控制台是否有错误，确认 Vite 开发服务器正常运行。

**Q: 构建后的 exe 文件无法运行？**  
A: 确认系统已安装 WebView2 运行时，尝试以管理员身份运行。

**Q: 修改代码后没有生效？**  
A: 开发模式下应自动重载，如未生效可手动重启 `wails dev`。

#### 性能优化建议

- **开发时**：使用 `wails dev` 享受热重载便利
- **测试时**：使用 `wails build` 生成正式版进行测试
- **发布时**：添加 `-compress` 参数减小文件体积

#### 代码规范

- Go 代码遵循 [Effective Go](https://go.dev/doc/effective_go)
- Vue 代码遵循 [Vue Style Guide](https://vuejs.org/style-guide/)
- 提交前请运行 `go fmt ./...` 格式化 Go 代码

---

## 📄 许可证

本项目遵循与原项目相同的开源协议。使用本项目时请遵守相关法律法规，仅用于个人学习和研究目的。

---

## 🙏 致谢

- **[Majjcom/ncmDumper](https://github.com/Majjcom/ncmDumper)**：提供核心解密算法
- **[Wails](https://wails.io/)**：优秀的 Go + Web 桌面应用框架
- **[Vue.js](https://vuejs.org/)**：渐进式 JavaScript 框架

---

## 📮 反馈与支持

如有问题或建议，欢迎通过以下方式反馈：
- 提交 Issue
- 参与讨论

---

**免责声明**：本工具仅供学习研究使用，请尊重音乐版权，支持正版音乐。
