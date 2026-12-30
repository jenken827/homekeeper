package pfm

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"jenken827.com/jenken827/homekeeper/globals"
	"jenken827.com/jenken827/homekeeper/internal/llog"
)

const credentialKeyFile = "pfm_credential.key"

var (
	credentialKeyOnce sync.Once
	credentialKey     []byte
	credentialKeyErr  error
)

// Seal 用实例级 AES-GCM 密钥加密 PFM 凭据/轮询密钥，返回 base64(nonce||ciphertext)。
func Seal(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	key, err := loadCredentialKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.RawStdEncoding.EncodeToString(out), nil
}

// Open 解密 Seal 的输出；密文被篡改或密钥丢失时返回错误。
func Open(encoded string) (string, error) {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return "", nil
	}
	key, err := loadCredentialKey()
	if err != nil {
		return "", err
	}
	data, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("decode credential ciphertext: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return "", errors.New("credential ciphertext is truncated")
	}
	nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func loadCredentialKey() ([]byte, error) {
	credentialKeyOnce.Do(func() {
		if strings.TrimSpace(globals.DataDir) == "" {
			credentialKeyErr = errors.New("data dir is empty")
			return
		}
		if err := os.MkdirAll(globals.DataDir, 0o755); err != nil {
			credentialKeyErr = err
			return
		}
		path := filepath.Join(globals.DataDir, credentialKeyFile)
		if raw, err := os.ReadFile(path); err == nil {
			key, derr := base64.RawStdEncoding.DecodeString(strings.TrimSpace(string(raw)))
			if derr == nil && len(key) == 32 {
				credentialKey = key
				return
			}
			credentialKeyErr = fmt.Errorf("invalid %s: expected 32-byte base64 key", credentialKeyFile)
			return
		} else if !os.IsNotExist(err) {
			credentialKeyErr = err
			return
		}
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			credentialKeyErr = err
			return
		}
		if err := writeFileExclusive(path, []byte(base64.RawStdEncoding.EncodeToString(key)+"\n")); err != nil {
			credentialKeyErr = err
			return
		}
		// 并发启动时另一个进程可能先写成功：始终以落盘内容为准，避免进程间密钥不一致。
		raw, err := os.ReadFile(path)
		if err != nil {
			credentialKeyErr = err
			return
		}
		persisted, derr := base64.RawStdEncoding.DecodeString(strings.TrimSpace(string(raw)))
		if derr != nil || len(persisted) != 32 {
			credentialKeyErr = fmt.Errorf("invalid %s after write", credentialKeyFile)
			return
		}
		credentialKey = persisted
		llog.L().Infof("generated PFM credential encryption key: %s", path)
	})
	return credentialKey, credentialKeyErr
}

func writeFileExclusive(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			// 并发启动时另一个进程已写好，重新读取即可。
			return nil
		}
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	return f.Close()
}
