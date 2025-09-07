package main

import (
	"image/color"
	"machine"

	"tinygo.org/x/drivers/ssd1306"
)

func main() {
	const Width, Height int16 = 128, 64

	machine.I2C0.Configure(machine.I2CConfig{
		Frequency: 2.8 * machine.MHz,
		SDA:       machine.GPIO12,
		SCL:       machine.GPIO13,
	})

	display := ssd1306.NewI2C(machine.I2C0)
	display.Configure(ssd1306.Config{
		Address: 0x3C,
		Width:   Width,
		Height:  Height,
	})
	display.ClearDisplay()

	white := color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	black := color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xFF}

	lifegame, err := NewLifeGame(int(Width), int(Height))
	if err != nil {
		panic(err)
	}

	lifegame.InitRandom()

	for {

		cells := lifegame.GetCells()

		for h := range cells {
			for w := range cells[h] {

				color := black
				if cells[h][w] {
					color = white
				}

				display.SetPixel(int16((w*2)+0), int16((h*2)+0), color)
				display.SetPixel(int16((w*2)+0), int16((h*2)+1), color)
				display.SetPixel(int16((w*2)+1), int16((h*2)+0), color)
				display.SetPixel(int16((w*2)+1), int16((h*2)+1), color)
			}
		}
		display.Display()
	}
}
