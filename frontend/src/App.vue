<template>
  <div class="app">
    <div class="container">
      <!-- 标题 -->
      <header class="header">
        <h1>🎵 网易云音乐NCM解密工具</h1>
        <p class="subtitle">支持批量解密，自动复制歌词文件</p>
      </header>

      <!-- 文件选择区域 -->
      <section class="file-section">
        <div class="button-group">
          <button @click="selectFiles" class="btn btn-primary">
            📁 选择 NCM 文件
          </button>
          <button @click="selectDirectory" class="btn btn-secondary">
            📂 选择目录
          </button>
          <button @click="clearFiles" class="btn btn-danger" v-if="files.length > 0">
            🗑️ 清空列表
          </button>
        </div>

        <!-- 文件列表 -->
        <div v-if="files.length > 0" class="file-list">
          <h3>已选择 {{ files.length }} 个文件</h3>
          <ul>
            <li v-for="(file, index) in files" :key="index" class="file-item">
              <span class="file-name">{{ getFileName(file) }}</span>
              <button @click="removeFile(index)" class="btn-remove">×</button>
            </li>
          </ul>
        </div>
      </section>

      <!-- 输出目录选择 -->
      <section class="output-section">
        <label>输出目录：</label>
        <div class="output-path">
          <input 
            type="text" 
            v-model="outputDir" 
            placeholder="选择输出目录"
            readonly
          />
          <button @click="selectOutputDir" class="btn btn-small">浏览...</button>
        </div>
      </section>

      <!-- 选项 -->
      <section class="options-section">
        <label class="checkbox-label">
          <input type="checkbox" v-model="copyLyrics" />
          <span>自动复制同名 .lrc 歌词文件</span>
        </label>
      </section>

      <!-- 操作按钮 -->
      <section class="action-section">
        <button 
          @click="startDecrypt" 
          :disabled="files.length === 0 || !outputDir || isProcessing"
          class="btn btn-decrypt"
        >
          {{ isProcessing ? '解密中...' : '开始解密' }}
        </button>
      </section>

      <!-- 进度显示 -->
      <section v-if="isProcessing" class="progress-section">
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: progress + '%' }"></div>
        </div>
        <p class="progress-text">
          正在处理: {{ currentFile }}
        </p>
      </section>

      <!-- 结果展示 -->
      <section v-if="results.length > 0" class="results-section">
        <div class="results-header">
          <h3>解密结果</h3>
          <button @click="clearResults" class="btn btn-small btn-clear">
            🗑️ 清除结果
          </button>
        </div>
        <div class="stats">
          <div class="stat-item success">
            <span class="stat-number">{{ successCount }}</span>
            <span class="stat-label">成功</span>
          </div>
          <div class="stat-item failed">
            <span class="stat-number">{{ failedCount }}</span>
            <span class="stat-label">失败</span>
          </div>
          <div class="stat-item lyrics">
            <span class="stat-number">{{ lyricsCount }}</span>
            <span class="stat-label">歌词</span>
          </div>
        </div>

        <div class="result-list">
          <div 
            v-for="(result, index) in results" 
            :key="index"
            :class="['result-item', result.success ? 'success' : 'failed']"
          >
            <div class="result-header">
              <span class="result-status">
                {{ result.success ? '✓' : '✗' }}
              </span>
              <span class="result-filename">{{ getFileName(result.input_file) }}</span>
            </div>
            <div v-if="result.success" class="result-info">
              <p>格式: {{ result.format }}</p>
              <p v-if="result.lyrics_file">歌词: ✓ 已复制</p>
              <p class="output-path">输出: {{ result.output_file }}</p>
            </div>
            <div v-else class="result-error">
              <p>{{ result.error_message }}</p>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { DecryptFiles, SelectFiles, SelectDirectory, ScanDirectory } from '../wailsjs/go/main/App'

// 状态
const files = ref<string[]>([])
const outputDir = ref('')
const copyLyrics = ref(true)
const isProcessing = ref(false)
const currentFile = ref('')
const progress = ref(0)
const results = ref<any[]>([])
const successCount = ref(0)
const failedCount = ref(0)
const lyricsCount = ref(0)

// 选择文件
async function selectFiles() {
  try {
    const selected = await SelectFiles()
    
    if (selected && selected.length > 0) {
      files.value.push(...selected)
      // 去重
      files.value = [...new Set(files.value)]
    }
  } catch (error) {
    console.error('选择文件失败:', error)
  }
}

// 选择目录
async function selectDirectory() {
  try {
    const selected = await SelectDirectory()
    
    if (selected) {
      // 调用后端扫描目录
      const ncmFiles = await ScanDirectory(selected)
      
      if (ncmFiles && ncmFiles.length > 0) {
        // 将扫描到的文件添加到列表中（去重）
        files.value.push(...ncmFiles)
        files.value = [...new Set(files.value)]
        
        // 显示友好提示
        alert(`成功找到 ${ncmFiles.length} 个 NCM 文件`)
      } else {
        // 没有找到 NCM 文件
        alert('该目录下没有找到 .ncm 文件')
      }
    }
  } catch (error) {
    console.error('扫描目录失败:', error)
    alert('扫描目录时发生错误')
  }
}

// 选择输出目录
async function selectOutputDir() {
  try {
    const selected = await SelectDirectory()
    
    if (selected) {
      outputDir.value = selected
    }
  } catch (error) {
    console.error('选择输出目录失败:', error)
  }
}

// 移除文件
function removeFile(index: number) {
  files.value.splice(index, 1)
}

// 清空文件列表
function clearFiles() {
  files.value = []
}

// 清除解密结果
function clearResults() {
  results.value = []
  successCount.value = 0
  failedCount.value = 0
  lyricsCount.value = 0
}

// 获取文件名
function getFileName(path: string): string {
  return path.split(/[\\/]/).pop() || path
}

// 开始解密
async function startDecrypt() {
  if (files.value.length === 0 || !outputDir.value) {
    return
  }

  isProcessing.value = true
  progress.value = 0
  results.value = []
  successCount.value = 0
  failedCount.value = 0
  lyricsCount.value = 0

  try {
    // 模拟进度更新
    const totalFiles = files.value.length
    for (let i = 0; i < totalFiles; i++) {
      currentFile.value = getFileName(files.value[i])
      progress.value = Math.round(((i + 1) / totalFiles) * 100)
      
      // 等待一小段时间让 UI 更新
      await new Promise(resolve => setTimeout(resolve, 50))
    }

    // 调用后端解密
    const result = await DecryptFiles(files.value, outputDir.value, copyLyrics.value)
    
    // 更新结果
    results.value = result.results || []
    successCount.value = result.success_count || 0
    failedCount.value = result.failed_count || 0
    lyricsCount.value = result.lyrics_count || 0
    
  } catch (error) {
    console.error('解密失败:', error)
    alert('解密过程中发生错误')
  } finally {
    isProcessing.value = false
    currentFile.value = ''
  }
}
</script>

<style scoped>
.app {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

.container {
  max-width: 800px;
  margin: 0 auto;
  background: white;
  border-radius: 12px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.1);
  padding: 30px;
}

.header {
  text-align: center;
  margin-bottom: 30px;
}

.header h1 {
  color: #333;
  font-size: 28px;
  margin: 0 0 10px 0;
}

.subtitle {
  color: #666;
  font-size: 14px;
  margin: 0;
}

.file-section {
  margin-bottom: 25px;
}

.button-group {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
}

.btn {
  padding: 12px 24px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s;
  font-weight: 500;
}

.btn-primary {
  background: #667eea;
  color: white;
}

.btn-primary:hover {
  background: #5568d3;
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
}

.btn-secondary {
  background: #f0f0f0;
  color: #333;
}

.btn-secondary:hover {
  background: #e0e0e0;
}

.btn-small {
  padding: 8px 16px;
  font-size: 13px;
}

.btn-decrypt {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  width: 100%;
  padding: 15px;
  font-size: 16px;
  font-weight: 600;
}

.btn-decrypt:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
}

.btn-decrypt:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-remove {
  background: #ff4757;
  color: white;
  border: none;
  border-radius: 50%;
  width: 24px;
  height: 24px;
  cursor: pointer;
  font-size: 16px;
  line-height: 1;
}

.btn-remove:hover {
  background: #ff3344;
}

.btn-danger {
  background: #ff4757;
  color: white;
}

.btn-danger:hover {
  background: #ff3344;
}

.btn-clear {
  background: #f0f0f0;
  color: #666;
}

.btn-clear:hover {
  background: #e0e0e0;
  color: #333;
}

.file-list {
  background: #f8f9fa;
  border-radius: 8px;
  padding: 15px;
}

.file-list h3 {
  margin: 0 0 10px 0;
  color: #333;
  font-size: 16px;
}

.file-list ul {
  list-style: none;
  padding: 0;
  margin: 0;
  max-height: 200px;
  overflow-y: auto;
}

.file-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 12px;
  background: white;
  margin-bottom: 5px;
  border-radius: 6px;
  border: 1px solid #e0e0e0;
}

.file-name {
  font-size: 13px;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  margin-right: 10px;
}

.output-section {
  margin-bottom: 20px;
}

.output-section label {
  display: block;
  margin-bottom: 8px;
  color: #333;
  font-weight: 500;
}

.output-path {
  display: flex;
  gap: 10px;
}

.output-path input {
  flex: 1;
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 13px;
}

.options-section {
  margin-bottom: 25px;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: #333;
}

.checkbox-label input[type="checkbox"] {
  width: 18px;
  height: 18px;
  cursor: pointer;
}

.action-section {
  margin-bottom: 25px;
}

.progress-section {
  margin-bottom: 25px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 8px;
}

.progress-section h3 {
  margin: 0 0 15px 0;
  color: #333;
  font-size: 16px;
}

.progress-bar {
  height: 8px;
  background: #e0e0e0;
  border-radius: 4px;
  overflow: hidden;
  margin-bottom: 10px;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
  transition: width 0.3s;
}

.progress-text {
  color: #666;
  font-size: 13px;
  margin: 0;
}

.results-section {
  padding: 20px;
  background: #f8f9fa;
  border-radius: 8px;
}

.results-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.results-header h3 {
  margin: 0;
  color: #333;
  font-size: 16px;
}

.stats {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
}

.stat-item {
  flex: 1;
  padding: 15px;
  border-radius: 8px;
  text-align: center;
}

.stat-item.success {
  background: #d4edda;
  color: #155724;
}

.stat-item.failed {
  background: #f8d7da;
  color: #721c24;
}

.stat-item.lyrics {
  background: #d1ecf1;
  color: #0c5460;
}

.stat-number {
  display: block;
  font-size: 24px;
  font-weight: bold;
  margin-bottom: 5px;
}

.stat-label {
  font-size: 13px;
}

.result-list {
  max-height: 300px;
  overflow-y: auto;
}

.result-item {
  padding: 12px;
  margin-bottom: 10px;
  border-radius: 6px;
  border-left: 4px solid;
}

.result-item.success {
  background: #d4edda;
  border-left-color: #28a745;
}

.result-item.failed {
  background: #f8d7da;
  border-left-color: #dc3545;
}

.result-header {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}

.result-status {
  font-size: 18px;
  font-weight: bold;
}

.result-item.success .result-status {
  color: #28a745;
}

.result-item.failed .result-status {
  color: #dc3545;
}

.result-filename {
  font-weight: 500;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}

.result-info {
  font-size: 13px;
  color: #666;
}

.result-info p {
  margin: 3px 0;
}

.output-path {
  color: #667eea;
  word-break: break-all;
}

.result-error {
  font-size: 13px;
  color: #721c24;
}

.result-error p {
  margin: 0;
}
</style>
