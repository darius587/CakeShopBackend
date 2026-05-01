package services

import (
	"fmt"

	"github.com/go-resty/resty/v2"
)

func SendOrderToDelivery(orderID uint) (string, error) {
	client := resty.New()

	client.OnBeforeRequest(func(c *resty.Client, req *resty.Request) error {
		fmt.Println("[Resty] Request:", req.Method, req.URL)
		return nil
	})

	client.OnAfterResponse(func(c *resty.Client, resp *resty.Response) error {
		fmt.Println("[Resty] Response:", resp.StatusCode())
		return nil
	})

	resp, err := client.R().
		SetHeader("Accept", "application/json").
		SetBody(map[string]interface{}{
			"order_id": orderID,
		}).
		Post("http://localhost:8082/delivery")

	if err != nil {
		return "", err
	}

	return resp.String(), nil
}
