package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

func main() {
	input := "hello world"

	// 1. Convert the input string to a byte slice.
	data := []byte(input)

	// 2. Compute the MD5 hash. md5.Sum returns a [16]byte array.
	// The `[:]` converts the array to a slice.
	hashInBytes := md5.Sum(data)

	// 3. Convert the byte slice to a hexadecimal string representation.
	// This is the common 32-character MD5 format.
	md5Hash := hex.EncodeToString(hashInBytes[:])

	fmt.Printf("Input: %s\n", input)
	fmt.Printf("MD5 Hash: %s\n", md5Hash)
	// Example output for "hello world": 5eb63bbbe01eeed093cb22bb8f5acdc3
}

