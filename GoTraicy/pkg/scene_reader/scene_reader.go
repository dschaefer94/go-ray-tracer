package scene_reader
import (
	"GoTraicy/pkg/lina"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Scene struct {
	Camera          Camera
	BackgroundColor lina.Vec3D
	NRayBounces     int
	PointLights      []PointLight
	Materials        []Material
	Spheres          []Sphere
}

type Camera struct {
	Eye         lina.Vec3D
	View        lina.Vec3D
	Up          lina.Vec3D
	Fovy        float64
	Near        float64
	XResolution int
	YResolution int
	Far         float64
}

type PointLight struct {
	Position lina.Vec3D
	Color    lina.Vec3D
}

type Material struct {
	Ambient     lina.Vec3D
	Diffuse     lina.Vec3D
	Specular    lina.Vec3D
	Shininess   int
	Reflectance float64
}

type Sphere struct {
	MaterialIndex int
	Center        lina.Vec3D
	Radius        float64
}

//Rückgabewert ist ein Zeiger auf eine Scene oder ein Error - eins ist immer nil)
func ReadScene(path string) (*Scene, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("scene file konnte nicht geöffnet werden: %w", err)
	}
	defer file.Close()

    //leere Szene (Pointer)
	scene := &Scene{}
	/*
	scene := &Scene{
    	PointLights: make([]PointLight, 0, 10),
    	Materials:   make([]Material, 0, 50),
    	Spheres:     make([]Sphere, 0, 1000),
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
		if line == "" {
			continue
		}
        //zerlegt die Zeile in ein Wortarray
		fields := strings.Fields(line)
		//Objekt ist das erste Wort der Zeile. Falls ein Doppelpunkt am Ende des Wortes ist: weg damit
		keyword := strings.TrimSuffix(fields[0], ":")

		switch keyword {
		case "camera":
			camera, err := parseCamera(fields)
			if err != nil {
				return nil, fmt.Errorf("zeile %d: %w", lineNumber, err)
			}
			scene.Camera = camera

		case "bg_color":
			color, err := parseVec3(fields, 1)
			if err != nil {
				return nil, fmt.Errorf("zeile %d: bg_color: %w", lineNumber, err)
			}
			scene.BackgroundColor = color

		case "n_ray_bounces":
			if len(fields) != 2 {
				return nil, fmt.Errorf("zeile %d: n_ray_bounces erwartet 1 Wert", lineNumber)
			}

			bounces, err := strconv.Atoi(fields[1])
			if err != nil {
				return nil, fmt.Errorf("zeile %d: n_ray_bounces ist keine ganze Zahl: %w", lineNumber, err)
			}
			scene.NRayBounces = bounces

		case "point_light":
			light, err := parsePointLight(fields)
			if err != nil {
				return nil, fmt.Errorf("zeile %d: %w", lineNumber, err)
			}
			scene.PointLights = append(scene.PointLights, light)

		case "material":
			material, err := parseMaterial(fields)
			if err != nil {
				return nil, fmt.Errorf("zeile %d: %w", lineNumber, err)
			}
			scene.Materials = append(scene.Materials, material)

		case "sphere":
			sphere, err := parseSphere(fields)
			if err != nil {
				return nil, fmt.Errorf("zeile %d: %w", lineNumber, err)
			}
			scene.Spheres = append(scene.Spheres, sphere)

		default:
			return nil, fmt.Errorf("zeile %d: unbekanntes Schlüsselwort %q", lineNumber, keyword)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("fehler beim Lesen der Datei: %w", err)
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

func parseCamera(fields []string) (Camera, error) {
	if len(fields) != 15 {
		return Camera{}, fmt.Errorf("camera erwartet 14 Werte, bekommen: %d", len(fields)-1)
	}

	eye, err := parseVec3(fields, 1)
	if err != nil {
		return Camera{}, fmt.Errorf("eye: %w", err)
	}

	view, err := parseVec3(fields, 4)
	if err != nil {
		return Camera{}, fmt.Errorf("view: %w", err)
	}

	up, err := parseVec3(fields, 7)
	if err != nil {
		return Camera{}, fmt.Errorf("up: %w", err)
	}

	fovy, err := parseFloat(fields[10])
	if err != nil {
		return Camera{}, fmt.Errorf("fovy: %w", err)
	}

	near, err := parseFloat(fields[11])
	if err != nil {
		return Camera{}, fmt.Errorf("near: %w", err)
	}

	xResolution, err := strconv.Atoi(fields[12])
	if err != nil {
		return Camera{}, fmt.Errorf("x_resolution: %w", err)
	}

	yResolution, err := strconv.Atoi(fields[13])
	if err != nil {
		return Camera{}, fmt.Errorf("y_resolution: %w", err)
	}

	far, err := parseFloat(fields[14])
	if err != nil {
		return Camera{}, fmt.Errorf("far: %w", err)
	}

	return Camera{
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

func parsePointLight(fields []string) (PointLight, error) {
	if len(fields) != 7 {
		return PointLight{}, fmt.Errorf("point_light erwartet 6 Werte, bekommen: %d", len(fields)-1)
	}

	position, err := parseVec3(fields, 1)
	if err != nil {
		return PointLight{}, fmt.Errorf("position: %w", err)
	}

	color, err := parseVec3(fields, 4)
	if err != nil {
		return PointLight{}, fmt.Errorf("color: %w", err)
	}

	return PointLight{
		Position: position,
		Color:    color,
	}, nil
}

func parseMaterial(fields []string) (Material, error) {
	if len(fields) != 12 {
		return Material{}, fmt.Errorf("material erwartet 11 Werte, bekommen: %d", len(fields)-1)
	}

	ambient, err := parseVec3(fields, 1)
	if err != nil {
		return Material{}, fmt.Errorf("ambient: %w", err)
	}

	diffuse, err := parseVec3(fields, 4)
	if err != nil {
		return Material{}, fmt.Errorf("diffuse: %w", err)
	}

	specular, err := parseVec3(fields, 7)
	if err != nil {
		return Material{}, fmt.Errorf("specular: %w", err)
	}

	shininess, err := strconv.Atoi(fields[10])
	if err != nil {
		return Material{}, fmt.Errorf("shininess: %w", err)
	}

	reflectance, err := parseFloat(fields[11])
	if err != nil {
		return Material{}, fmt.Errorf("reflectance: %w", err)
	}

	return Material{
		Ambient:     ambient,
		Diffuse:     diffuse,
		Specular:    specular,
		Shininess:   shininess,
		Reflectance: reflectance,
	}, nil
}

func parseSphere(fields []string) (Sphere, error) {
	if len(fields) != 6 {
		return Sphere{}, fmt.Errorf("sphere erwartet 5 Werte, bekommen: %d", len(fields)-1)
	}

	materialIndex, err := strconv.Atoi(fields[1])
	if err != nil {
		return Sphere{}, fmt.Errorf("material_idx: %w", err)
	}

	center, err := parseVec3(fields, 2)
	if err != nil {
		return Sphere{}, fmt.Errorf("center: %w", err)
	}

	radius, err := parseFloat(fields[5])
	if err != nil {
		return Sphere{}, fmt.Errorf("radius: %w", err)
	}

	return Sphere{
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

	return lina.Vec3D{
		X: x,
		Y: y,
		Z: z,
	}, nil
}

func parseFloat(value string) (float64, error) {
	value = strings.TrimSuffix(value, ",")

	result, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("%q ist keine float64-Zahl", value)
	}

	return result, nil
}

