package ncm

import (
	"crypto/aes"
	"encoding/hex"
)

// 固定密钥
var (
	coreKey = mustHexDecode("687A4852416D736F356B496E62617857")
	metaKey = mustHexDecode("2331346C6A6B5F215C5D2630553C2728")
)

func mustHexDecode(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// xorBytes 对数据进行 XOR 操作
func xorBytes(data []byte, key byte) {
	for i := range data {
		data[i] ^= key
	}
}

// decryptAES AES-ECB 解密
func decryptAES(key, data []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	result := make([]byte, len(data))
	blockSize := block.BlockSize()

	for i := 0; i < len(data); i += blockSize {
		block.Decrypt(result[i:i+blockSize], data[i:i+blockSize])
	}

	return result, nil
}

// pkcs7Unpad PKCS7 去填充
func pkcs7Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}

	padding := int(data[len(data)-1])
	if padding > len(data) || padding == 0 {
		return nil, nil
	}

	for i := len(data) - padding; i < len(data); i++ {
		if data[i] != byte(padding) {
			return nil, nil
		}
	}

	return data[:len(data)-padding], nil
}
