package services

import (
	"os"

	"github.com/go-resty/resty/v2"
)

func SendOrderToDelivery(orderID uint) (string, error) {
	
	if os.Getenv("APP_ENV") == "test" {
		return "mock delivery success", nil
	}

	client := resty.New()

	resp, err := client.R().
		SetHeader("Accept", "application/json").
		SetBody(map[string]interface{}{
			"order_id": orderID,
		}).
		Post("http://delivery:8082/delivery")

	if err != nil {
		return "", err
	}

	return resp.String(), nil
}
