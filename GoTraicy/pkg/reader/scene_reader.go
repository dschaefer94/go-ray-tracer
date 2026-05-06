package reader

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"GoTraicy/pkg/domain"
	"GoTraicy/pkg/lina"
)

//Rückgabewert ist ein Zeiger auf eine Scene oder ein Error - eins ist immer nil)
func ReadScene(path string) (*domain.Scene, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("scene file konnte nicht geöffnet werden: %w", err)
	}
	defer file.Close()

	//leere Szene (Pointer)
	scene := &domain.Scene{}
	/*
		scene := &domain.Scene{
	    	PointLights: make([]domain.PointLight, 0, 10),
	    	Materials:   make([]domain.Material, 0, 50),
	    	Spheres:     make([]domain.Sphere, 0, 1000),
	    }
	*/

	//Datei lesen und unliebsame Zeichen entfernen
	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()

		line = removeComment(line)
		line = strings.TrimSpace(line)

		//Leere Zeilen ignorieren
		if len(line) == 0 {
			continue
		}

		//splitte die Zeile in ihre Tokens
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		keyword := strings.TrimSuffix(fields[0], ":")
		switch keyword {
		case "camera":
			camera, err := parseCamera(fields)
			if err != nil {
				return nil, fmt.Errorf("fehler in Zeile %d: %w", lineNumber, err)
			}
			scene.Camera = camera

		case "bg_color":
			color, err := parseVec3(fields, 1)
			if err != nil {
				return nil, fmt.Errorf("fehler in Zeile %d: bg_color: %w", lineNumber, err)
			}
			scene.BackgroundColor = color

		case "n_ray_bounces":
			if len(fields) != 2 {
				return nil, fmt.Errorf("fehler in Zeile %d: n_ray_bounces erwartet 1 Wert", lineNumber)
			}

			bounces, err := strconv.Atoi(fields[1])
			if err != nil {
				return nil, fmt.Errorf("fehler in Zeile %d: n_ray_bounces ist keine ganze Zahl: %w", lineNumber, err)
			}
			scene.NRayBounces = bounces

		case "point_light":
			pointLight, err := parsePointLight(fields)
			if err != nil {
				return nil, fmt.Errorf("fehler in Zeile %d: %w", lineNumber, err)
			}
			scene.PointLights = append(scene.PointLights, pointLight)

		case "material":
			material, err := parseMaterial(fields)
			if err != nil {
				return nil, fmt.Errorf("fehler in Zeile %d: %w", lineNumber, err)
			}
			scene.Materials = append(scene.Materials, material)

		case "sphere":
			sphere, err := parseSphere(fields)
			if err != nil {
				return nil, fmt.Errorf("fehler in Zeile %d: %w", lineNumber, err)
			}
			scene.Spheres = append(scene.Spheres, sphere)

		default:
			return nil, fmt.Errorf("fehler in Zeile %d: unbekannte Anweisung %s", lineNumber, fields[0])
		}

	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("fehler beim Scannen der Datei: %w", err)
	}

	return scene, nil
}

func removeComment(line string) string {
	commentIndex := strings.Index(line, "#")
	if commentIndex == -1 {
		return line
	}

	return line[:commentIndex]
}

func parseCamera(fields []string) (domain.Camera, error) {
	if len(fields) != 15 {
		return domain.Camera{}, fmt.Errorf("camera erwartet 14 Werte, bekommen: %d", len(fields)-1)
	}

	eye, err := parseVec3(fields, 1)
	if err != nil {
		return domain.Camera{}, fmt.Errorf("eye: %w", err)
	}

	view, err := parseVec3(fields, 4)
	if err != nil {
		return domain.Camera{}, fmt.Errorf("view: %w", err)
	}

	up, err := parseVec3(fields, 7)
	if err != nil {
		return domain.Camera{}, fmt.Errorf("up: %w", err)
	}

	fovy, err := parseFloat(fields[10])
	if err != nil {
		return domain.Camera{}, fmt.Errorf("fovy: %w", err)
	}

	near, err := parseFloat(fields[11])
	if err != nil {
		return domain.Camera{}, fmt.Errorf("near: %w", err)
	}

	xResolutionParsed, err := strconv.ParseUint(fields[12], 10, 16)
	if err != nil {
		return domain.Camera{}, fmt.Errorf("x_resolution: %w", err)
	}
	xResolution := uint16(xResolutionParsed)

	yResolutionParsed, err := strconv.ParseUint(fields[13], 10, 16)
	if err != nil {
		return domain.Camera{}, fmt.Errorf("y_resolution: %w", err)
	}
	yResolution := uint16(yResolutionParsed)

	far, err := parseFloat(fields[14])
	if err != nil {
		return domain.Camera{}, fmt.Errorf("far: %w", err)
	}

	return domain.Camera{
		Eye:         eye,
		View:        view,
		Up:          up,
		Fovy:        fovy,
		Near:        near,
		XResolution: xResolution,
		YResolution: yResolution,
		Far:         far,
	}, nil
}

func parsePointLight(fields []string) (domain.PointLight, error) {
	if len(fields) != 7 {
		return domain.PointLight{}, fmt.Errorf("point_light erwartet 6 Werte, bekommen: %d", len(fields)-1)
	}

	position, err := parseVec3(fields, 1)
	if err != nil {
		return domain.PointLight{}, fmt.Errorf("position: %w", err)
	}

	color, err := parseVec3(fields, 4)
	if err != nil {
		return domain.PointLight{}, fmt.Errorf("color: %w", err)
	}

	return domain.PointLight{
		Position: position,
		Color:    color,
	}, nil
}

func parseMaterial(fields []string) (domain.Material, error) {
	if len(fields) != 12 {
		return domain.Material{}, fmt.Errorf("material erwartet 11 Werte, bekommen: %d", len(fields)-1)
	}

	ambient, err := parseVec3(fields, 1)
	if err != nil {
		return domain.Material{}, fmt.Errorf("ambient: %w", err)
	}

	diffuse, err := parseVec3(fields, 4)
	if err != nil {
		return domain.Material{}, fmt.Errorf("diffuse: %w", err)
	}

	specular, err := parseVec3(fields, 7)
	if err != nil {
		return domain.Material{}, fmt.Errorf("specular: %w", err)
	}

	shininess, err := strconv.Atoi(fields[10])
	if err != nil {
		return domain.Material{}, fmt.Errorf("shininess: %w", err)
	}

	reflectance, err := parseFloat(fields[11])
	if err != nil {
		return domain.Material{}, fmt.Errorf("reflectance: %w", err)
	}

	return domain.Material{
		Ambient:     ambient,
		Diffuse:     diffuse,
		Specular:    specular,
		Shininess:   shininess,
		Reflectance: reflectance,
	}, nil
}

func parseSphere(fields []string) (domain.Sphere, error) {
	if len(fields) != 6 {
		return domain.Sphere{}, fmt.Errorf("sphere erwartet 5 Werte, bekommen: %d", len(fields)-1)
	}

	materialIndex, err := strconv.Atoi(fields[1])
	if err != nil {
		return domain.Sphere{}, fmt.Errorf("material_idx: %w", err)
	}

	center, err := parseVec3(fields, 2)
	if err != nil {
		return domain.Sphere{}, fmt.Errorf("center: %w", err)
	}

	radius, err := parseFloat(fields[5])
	if err != nil {
		return domain.Sphere{}, fmt.Errorf("radius: %w", err)
	}

	return domain.Sphere{
		MaterialIndex: materialIndex,
		Center:        center,
		Radius:        radius,
	}, nil
}

func parseVec3(fields []string, start int) (lina.Vec3D, error) {
	if len(fields) <= start+2 {
		return lina.Vec3D{}, fmt.Errorf("Vec3D erwartet 3 Werte")
	}

	x, err := parseFloat(fields[start])
	if err != nil {
		return lina.Vec3D{}, fmt.Errorf("x: %w", err)
	}

	y, err := parseFloat(fields[start+1])
	if err != nil {
		return lina.Vec3D{}, fmt.Errorf("y: %w", err)
	}

	z, err := parseFloat(fields[start+2])
	if err != nil {
		return lina.Vec3D{}, fmt.Errorf("z: %w", err)
	}

	return lina.Vec3D{X: x, Y: y, Z: z}, nil
}

func parseFloat(s string) (float64, error) {
	s = strings.TrimSuffix(s, ",")

	floatVar, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("konnte nicht in float parsen: %w", err)
	}
	return floatVar, nil
}
