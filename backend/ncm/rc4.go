package ncm

// initRC4KeyBox 初始化 RC4 S盒
func initRC4KeyBox(keyData []byte) []byte {
	keyBox := make([]byte, 256)
	for i := 0; i < 256; i++ {
		keyBox[i] = byte(i)
	}

	var c, lastByte, keyOffset byte
	keyLength := len(keyData)

	for i := 0; i < 256; i++ {
		swap := keyBox[i]
		c = swap + lastByte + keyData[keyOffset]
		keyOffset++
		if int(keyOffset) >= keyLength {
			keyOffset = 0
		}
		keyBox[i] = keyBox[c]
		keyBox[c] = swap
		lastByte = c
	}

	return keyBox
}

// decryptAudioChunk 解密音频数据块
func decryptAudioChunk(chunk []byte, keyBox []byte) {
	chunkLength := len(chunk)
	if chunkLength == 0 {
		return
	}

	for i := 1; i <= chunkLength; i++ {
		j := byte(i & 0xff)
		idx := (keyBox[j] + keyBox[(keyBox[j]+j)&0xff]) & 0xff
		chunk[i-1] ^= keyBox[idx]
	}
}
