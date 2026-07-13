package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
)

func main() {
	keyBytes := make([]byte, 16)
	secretBytes := make([]byte, 32)
	rand.Read(keyBytes)
	rand.Read(secretBytes)

	key := "VVK-" + hex.EncodeToString(keyBytes)
	secret := hex.EncodeToString(secretBytes)

	env := fmt.Sprintf(`LIVEKIT_URL=http://localhost:7880
LIVEKIT_API_KEY=%s
LIVEKIT_API_SECRET=%s
VOICEVIDEO_API_KEY=%s
VOICEVIDEO_API_SECRET=%s
VOICEVIDEO_LISTEN_ADDR=:4000
`, key, secret, key, secret)

	os.WriteFile(".env", []byte(env), 0644)
	fmt.Println("API_KEY:", key)
	fmt.Println("API_SECRET:", secret)
	fmt.Println(".env written")
}
