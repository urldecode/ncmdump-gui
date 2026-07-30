package ncm

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Decryptor NCM 解密器
type Decryptor struct {
	bufferSize int
}

// DecryptResult 解密结果
type DecryptResult struct {
	Success      bool                   `json:"success"`
	InputFile    string                 `json:"input_file"`
	OutputFile   string                 `json:"output_file"`
	Format       string                 `json:"format"`
	LyricsFile   string                 `json:"lyrics_file,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
	ErrorMessage string                 `json:"error_message,omitempty"`
}

// NewDecryptor 创建新的解密器
func NewDecryptor() *Decryptor {
	return &Decryptor{
		bufferSize: 32 * 1024, // 32KB
	}
}

// DecryptFile 解密单个 NCM 文件
func (d *Decryptor) DecryptFile(inputPath, outputDir string, copyLyrics bool) (*DecryptResult, error) {
	result := &DecryptResult{
		InputFile: inputPath,
		Success:   false,
	}

	// 打开输入文件
	inputFile, err := os.Open(inputPath)
	if err != nil {
		result.ErrorMessage = "无法打开文件: " + err.Error()
		return result, err
	}
	defer inputFile.Close()

	// 读取并验证文件头 (8字节)
	header := make([]byte, 8)
	_, err = io.ReadFull(inputFile, header)
	if err != nil {
		result.ErrorMessage = "读取文件头失败: " + err.Error()
		return result, err
	}

	// 验证 NCM 格式
	if string(header) != "CTENFDAM" {
		result.ErrorMessage = "不是有效的 NCM 文件"
		return result, errors.New("invalid NCM file")
	}

	// 跳过 2 字节保留数据
	_, _ = inputFile.Seek(2, io.SeekCurrent)

	// 读取密钥数据长度
	keyDataLenBuf := make([]byte, 4)
	_, err = io.ReadFull(inputFile, keyDataLenBuf)
	if err != nil {
		result.ErrorMessage = "读取密钥长度失败: " + err.Error()
		return result, err
	}
	keyDataLen := binary.LittleEndian.Uint32(keyDataLenBuf)

	// 读取密钥数据
	keyData := make([]byte, keyDataLen)
	_, err = io.ReadFull(inputFile, keyData)
	if err != nil {
		result.ErrorMessage = "读取密钥数据失败: " + err.Error()
		return result, err
	}

	// XOR 解密密钥
	xorBytes(keyData, 0x64)

	// AES 解密密钥
	decryptedKey, err := decryptAES(coreKey, keyData)
	if err != nil {
		result.ErrorMessage = "AES 解密失败: " + err.Error()
		return result, err
	}

	// PKCS7 去填充
	decryptedKey, err = pkcs7Unpad(decryptedKey)
	if err != nil {
		result.ErrorMessage = "PKCS7 去填充失败: " + err.Error()
		return result, err
	}

	// 提取实际密钥（前17字节）
	realKey := decryptedKey[17:]

	// 读取元数据长度
	metaLenBuf := make([]byte, 4)
	_, err = io.ReadFull(inputFile, metaLenBuf)
	if err != nil {
		result.ErrorMessage = "读取元数据长度失败: " + err.Error()
		return result, err
	}
	metaLen := binary.LittleEndian.Uint32(metaLenBuf)

	// 读取元数据
	metaData := make([]byte, metaLen)
	_, err = io.ReadFull(inputFile, metaData)
	if err != nil {
		result.ErrorMessage = "读取元数据失败: " + err.Error()
		return result, err
	}

	// XOR 解密元数据
	xorBytes(metaData, 0x63)

	// 跳过 Base64 前缀 "163 key(Don't modify):"
	metaData = metaData[22:]

	// Base64 解码元数据
	decodedMeta, err := base64.StdEncoding.DecodeString(string(metaData))
	if err != nil {
		result.ErrorMessage = "Base64 解码失败: " + err.Error()
		return result, err
	}

	// AES 解密元数据
	decryptedMeta, err := decryptAES(metaKey, decodedMeta)
	if err != nil {
		result.ErrorMessage = "元数据 AES 解密失败: " + err.Error()
		return result, err
	}

	// PKCS7 去填充
	unpaddedMeta, err := pkcs7Unpad(decryptedMeta)
	if err != nil {
		result.ErrorMessage = "元数据 PKCS7 去填充失败: " + err.Error()
		return result, err
	}

	// 跳过 JSON 前缀 "music:"
	jsonStr := string(unpaddedMeta[6:])

	// 解析 JSON 元数据
	var metadata map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &metadata); err != nil {
		result.ErrorMessage = "解析元数据失败: " + err.Error()
		return result, err
	}
	result.Metadata = metadata

	var audioMeta audioMetadata
	if err := json.Unmarshal([]byte(jsonStr), &audioMeta); err != nil {
		result.ErrorMessage = "解析音频标签失败: " + err.Error()
		return result, err
	}

	// 获取音频格式
	format := "mp3"
	if audioMeta.Format != "" {
		format = audioMeta.Format
	}

	// 跳过 CRC32 (4字节) 和保留字节 (5字节)
	if _, err := inputFile.Seek(9, io.SeekCurrent); err != nil {
		result.ErrorMessage = "读取封面信息失败: " + err.Error()
		return result, err
	}
	var coverLenBuf [4]byte
	if _, err := io.ReadFull(inputFile, coverLenBuf[:]); err != nil {
		result.ErrorMessage = "读取封面长度失败: " + err.Error()
		return result, err
	}
	coverLen := binary.LittleEndian.Uint32(coverLenBuf[:])
	cover := make([]byte, coverLen)
	if _, err := io.ReadFull(inputFile, cover); err != nil {
		result.ErrorMessage = "读取封面失败: " + err.Error()
		return result, err
	}

	// 初始化 RC4 S盒
	keyBox := initRC4KeyBox(realKey)

	// 创建输出文件
	outputFileName := strings.TrimSuffix(filepath.Base(inputPath), ".ncm") + "." + format
	outputPath := filepath.Join(outputDir, outputFileName)

	outputFile, err := os.Create(outputPath)
	if err != nil {
		result.ErrorMessage = "创建输出文件失败: " + err.Error()
		return result, err
	}
	defer outputFile.Close()

	if format == "mp3" {
		if err := writeID3v23(outputFile, audioMeta, cover); err != nil {
			result.ErrorMessage = "写入 MP3 标签失败: " + err.Error()
			return result, err
		}
	}

	// 解密音频数据
	buffer := make([]byte, d.bufferSize)
	for {
		n, err := inputFile.Read(buffer)
		if n > 0 {
			decryptAudioChunk(buffer[:n], keyBox)
			_, writeErr := outputFile.Write(buffer[:n])
			if writeErr != nil {
				result.ErrorMessage = "写入输出文件失败: " + writeErr.Error()
				return result, writeErr
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			result.ErrorMessage = "读取音频数据失败: " + err.Error()
			return result, err
		}
	}

	// 复制歌词文件
	if copyLyrics {
		lrcPath := d.copyLyricsFile(inputPath, outputPath)
		if lrcPath != "" {
			result.LyricsFile = lrcPath
		}
	}

	result.Success = true
	result.OutputFile = outputPath
	result.Format = format

	return result, nil
}

// copyLyricsFile 复制同名的 LRC 歌词文件
func (d *Decryptor) copyLyricsFile(inputPath, outputPath string) string {
	lrcFile := strings.TrimSuffix(inputPath, ".ncm") + ".lrc"

	if _, err := os.Stat(lrcFile); os.IsNotExist(err) {
		return ""
	}

	outputLrc := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".lrc"

	// 读取歌词文件
	data, err := os.ReadFile(lrcFile)
	if err != nil {
		return ""
	}

	// 写入输出目录
	if err := os.WriteFile(outputLrc, data, 0644); err != nil {
		return ""
	}

	return outputLrc
}
