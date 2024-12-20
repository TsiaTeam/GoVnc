package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"
)

func encrypt(key, text []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	ciphertext := make([]byte, aes.BlockSize+len(text))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}

	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], text)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func generateRandomKey(length int) ([]byte, error) {
	key := make([]byte, length)
	_, err := rand.Read(key)
	if err != nil {
		return nil, err
	}
	return key, nil
}

func main() {
	if len(os.Args) != 5 {
		fmt.Println("使用方法: ./encrypt bucketName accessKeyId accessKeySecret endpoint")
		os.Exit(1)
	}

	// 生成32字节(256位)的随机密钥
	key, err := generateRandomKey(32)
	if err != nil {
		fmt.Printf("生成密钥失败: %v\n", err)
		os.Exit(1)
	}

	// 将密钥写入1.txt
	err = os.WriteFile("1.txt", key, 0600)
	if err != nil {
		fmt.Printf("写入密钥文件失败: %v\n", err)
		os.Exit(1)
	}

	// 组合参数
	text := fmt.Sprintf("%s:%s:%s:%s", os.Args[1], os.Args[2], os.Args[3], os.Args[4])

	// 加密
	encrypted, err := encrypt(key, []byte(text))
	if err != nil {
		fmt.Printf("加密失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("加密后的参数:")
	fmt.Println(encrypted)
	fmt.Println("\n使用方法:")
	fmt.Printf("./govnc -o \"%s\" -s 10\n", encrypted)
}