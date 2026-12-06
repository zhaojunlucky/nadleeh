package main

import (
	"fmt"
	"os"
	"os/exec"

	"nadleeh/pkg/versioncheck"

	log "github.com/sirupsen/logrus"
)

func upgradeHandler() {
	log.Info("Downloading latest nadleeh...")

	cmd := exec.Command("bash", "-c", "curl -sL https://docs.exia.app/nadleeh/install.sh | sudo bash")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Upgrade failed: %v", err)
	}

	// Clear cache so next start fetches fresh
	versioncheck.ClearCache()

	fmt.Println("✅ Upgrade complete. Restart nadleeh to use the new version.")
}
