package repository

import (
	"context"
	"email-send/internal/model"
	"fmt"
)

type SystemsRepository struct {
	systems map[string]*model.System
}

func NewSystemsRepository() *SystemsRepository {
	return &SystemsRepository{
		systems: map[string]*model.System{
			"OTP": {
				SystemName:  "OTP",
				SystemEmail: "nl-as-mcsapp@nlmk.com",
			},
		},
	}
}

func (r *SystemsRepository) GetSystemEmailByName(_ context.Context, systemName string) (*model.System, error) {
	if system, ok := r.systems[systemName]; !ok {
		return nil, fmt.Errorf("system '%s' not found", systemName)
	} else {
		return system, nil
	}
}
