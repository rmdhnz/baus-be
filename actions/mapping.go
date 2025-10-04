package actions

import (
	"baus_buff/allocator"
	"encoding/json"
	"net/http"

	"github.com/gobuffalo/buffalo"
)

type Customer struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Lat   string `json:"lat"`
	Lon   string `json:"lon"`
}

type SingleOrderPayload struct {
	OrderNo  string   `json:"order_no"`
	OutletID int      `json:"outlet_id"`
	Customer Customer `json:"customer"`
}

type DriverInput struct {
	ID int `json:"id"`
}

type BulkPayload struct {
	Orders  []SingleOrderPayload `json:"orders"`
	Drivers []DriverInput        `json:"drivers"`
}

func MapperHandler(c buffalo.Context) error {
	var wrapper struct {
		Payload BulkPayload `json:"payload"`
	}
	if err := json.NewDecoder(c.Request().Body).Decode(&wrapper); err != nil {
		return c.Render(http.StatusBadRequest, r.JSON(map[string]interface{}{"ok": false, "error": "invalid payload"}))
	}
	payload := wrapper.Payload

	// convert orders
	orders := []allocator.OrderNode{}
	for _, o := range payload.Orders {
		lat, lon, err := allocator.ParseLatLon(o.Customer.Lat, o.Customer.Lon)
		if err != nil {
			return c.Render(http.StatusBadRequest, r.JSON(map[string]interface{}{"ok": false, "error": "invalid lat/lon"}))
		}
		orders = append(orders, allocator.OrderNode{
			OrderNo: o.OrderNo,
			Lat:     lat,
			Lon:     lon,
		})
	}

	// convert drivers
	drivers := []allocator.Driver{}
	for _, d := range payload.Drivers {
		drivers = append(drivers, allocator.Driver{ID: d.ID})
	}

	// call allocator
	mapping, waiting, err := allocator.Allocate(orders, drivers)
	if err != nil {
		return c.Render(http.StatusBadRequest, r.JSON(map[string]interface{}{"ok": false, "error": err.Error()}))
	}

	// format output
	out := []map[string]interface{}{}
	for did, ords := range mapping {
		out = append(out, map[string]interface{}{
			"driver_id": did,
			"orders":    ords,
		})
	}

	return c.Render(http.StatusOK, r.JSON(map[string]interface{}{
		"ok":      true,
		"mapping": out,
		"waiting": waiting,
	}))
}
