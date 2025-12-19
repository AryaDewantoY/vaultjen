package main

import (
	"fmt"
	"log"
	"os"

	vault "github.com/hashicorp/vault/api"
)

func main() {
	addr := os.Getenv("VAULT_ADDR")
	fmt.Println("VAULT_ADDR =", addr)

	if addr == "" {
		log.Fatal("VAULT_ADDR is not set")
	}

	config := vault.DefaultConfig()
	config.Address = addr
	client, err := vault.NewClient(config)
	if err != nil {
		log.Fatal(err)
	}

	secret, err := client.Logical().Write("auth/approle/login", map[string]interface{}{
		"role_id":   os.Getenv("VAULT_ROLE_ID"),
		"secret_id": os.Getenv("VAULT_SECRET_ID"),
	})
	if err != nil {
		log.Fatal(err)
	}

	client.SetToken(secret.Auth.ClientToken)

	kv, err := client.Logical().Read("secret/data/myapp")
	if err != nil {
		log.Fatal(err)
	}

	data := kv.Data["data"].(map[string]interface{})
	fmt.Println("DB User:", data["db_user"])
}
