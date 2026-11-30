package config

import (
	"os"
	"fmt"
	"encoding/json"
)

func Load(path string) (Config, error) {
    cfg := Default()

    data, err := os.ReadFile(path)
    if err != nil {
        return cfg, fmt.Errorf("Read config: %w", err)
    }

    if err := json.Unmarshal(data, &cfg); err != nil {
        return cfg, fmt.Errorf("Parse config: %w", err)
    }

    if cfg.CmdPrefix == "" {
        return cfg, fmt.Errorf("cmd_prefix cannot be empty!")
    }

    return cfg, nil
}

