package app

import (
	"github.com/ContractorKeith/agentcron/internal/config"
	"github.com/ContractorKeith/agentcron/internal/memory"
)

func DefaultMemory(opts Options) (bool, error) {
	cfg, err := config.Load(opts.configOptions())
	if err != nil {
		return false, err
	}
	_, err = memory.Resolve(cfg.MDKBPath, cfg.MDKBRoot)
	return err == nil, nil
}
