package domain

import "GoTraicy/pkg/lina"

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
	XResolution uint16
	YResolution uint16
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