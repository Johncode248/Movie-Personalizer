package request

import (
	"fmt"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/Johncode248/Movie-Personalizer/library/errors"
	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func Bind(c echo.Context, dst any) error {
	if err := c.Bind(dst); err != nil {
		return fmt.Errorf("%w: malformed request body", errors.InvalidInput)
	}
	return c.Validate(dst)
}

func ItemRefFromPath(c echo.Context) (mediapg.ItemRef, error) {
	mt, err := mediapg.ParseMediaType(c.Param("type"))
	if err != nil {
		return mediapg.ItemRef{}, err
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		return mediapg.ItemRef{}, fmt.Errorf("%w: id must be a positive integer", errors.InvalidInput)
	}
	return mediapg.ItemRef{TMDBId: id, MediaType: mt}, nil
}

func QueryInt(c echo.Context, name string, def, minValue, maxValue int) (int, error) {
	raw := c.QueryParam(name)
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < minValue || n > maxValue {
		return 0, fmt.Errorf("%w: %s must be between %d and %d", errors.InvalidInput, name, minValue, maxValue)
	}
	return n, nil
}
