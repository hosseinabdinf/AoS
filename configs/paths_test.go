package configs

import (
	"AoS"
	"fmt"
	"github.com/stretchr/testify/assert"
	"path/filepath"
	"testing"
)

func TestPaths(t *testing.T) {
	root := AoS.FindRootPath()
	fmt.Println(root)

	t.Run("Test configs directory paths", func(t *testing.T) {
		configPath := filepath.Join(root, Configs)
		fmt.Println("Expected: ", configPath)
		assert.DirExists(t, configPath)
	})

	t.Run("Test keys directory paths", func(t *testing.T) {
		keysPath := filepath.Join(root, Keys)
		fmt.Println("Expected: ", keysPath)
		assert.DirExists(t, keysPath)
	})

	t.Run("Test Hypnogram Dataset paths", func(t *testing.T) {
		mnist := filepath.Join(root, HypnogramDS)
		fmt.Println("Expected: ", mnist)
		assert.DirExists(t, mnist)
	})
}
