package main

import (
	"GoTraicy/pkg/scene_reader"
	"fmt"
)

func main() {
	scene, err := scene_reader.ReadScene("pkg/scene_reader/TwoSpheres.scene")
	if err != nil {
		fmt.Println("Fehler beim Lesen der Szene:")
		fmt.Println(err)
		return
	}

	fmt.Println("Szene erfolgreich gelesen!")

	fmt.Printf("Kamera Eye: %+v\n", scene.Camera.Eye)
	fmt.Printf("Kamera View: %+v\n", scene.Camera.View)
	fmt.Printf("Kamera Up: %+v\n", scene.Camera.Up)

	fmt.Printf("Hintergrundfarbe: %+v\n", scene.BackgroundColor)
	fmt.Printf("Ray Bounces: %d\n", scene.NRayBounces)

	fmt.Printf("Anzahl Punktlichter: %d\n", len(scene.PointLights))
	fmt.Printf("Anzahl Materialien: %d\n", len(scene.Materials))
	fmt.Printf("Anzahl Kugeln: %d\n", len(scene.Spheres))

	if len(scene.Spheres) > 0 {
		fmt.Printf("Erste Kugel: %+v\n", scene.Spheres[0])
	}

	if len(scene.Spheres) > 1 {
		fmt.Printf("Zweite Kugel: %+v\n", scene.Spheres[1])
	}
}