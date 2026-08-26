package service

import (
    "config-service/internal/models"
    "config-service/internal/repository"
)

type ConfigService struct {
    Repo *repository.ConfigRepository
}

func (s *ConfigService) GetConfig(id string) (*models.Config, error) {
    return s.Repo.GetByID(id)
}

func (s *ConfigService) UpsertConfig(cfg models.Config) error {
    return s.Repo.Upsert(cfg)
}
