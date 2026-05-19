package service

import "inv-management-hl/domain"

type AlertConfigService struct {
	AlertConfigs map[string]*domain.AlertConfig
}

func NewAlertConfigService() *AlertConfigService {
	return &AlertConfigService{
		AlertConfigs: make(map[string]*domain.AlertConfig),
	}
}

func (as *AlertConfigService) AddAlertConfig(warehouseId, productId string, threshold int,
	listener domain.IReceiveAlert) *domain.AlertConfig {
	as.AlertConfigs["some_id"] = &domain.AlertConfig{
		ProductId:   productId,
		Threshold:   threshold,
		WarehouseId: warehouseId,
		Listener:    listener,
	}

	return as.AlertConfigs["some_id"]
}
