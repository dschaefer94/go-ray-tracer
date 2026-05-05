package lina

import "math"

type Vec3D struct {
	X, Y, Z float64
}

func (v1 *Vec3D) Add(v2 Vec3D) Vec3D {
	return Vec3D{
		v1.X + v2.X,
		v1.Y + v2.Y,
		v1.Z + v2.Z,
	}
}
func (v1 *Vec3D) Scale(factor float64) Vec3D {
	return Vec3D{
		v1.X * factor,
		v1.Y * factor,
		v1.Z * factor,
	}
}

func (v1 *Vec3D) Dot(v2 Vec3D) float64 {
	return v1.X*v2.X + v1.Y*v2.Y + v1.Z*v2.Z
}

func (v1 *Vec3D) Cross(v2 Vec3D) Vec3D {
	return Vec3D{
		v1.Y*v2.Z - v1.Z*v2.Y,
		v1.Z*v2.X - v1.X*v2.Z,
		v1.X*v2.Y - v1.Y*v2.X,
	}
}

func (v *Vec3D) Length() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y + v.Z*v.Z)
}

func (v *Vec3D) Normalized() Vec3D {
	return v.Scale(1 / v.Length())
}

func (v *Vec3D) Normalize() {
	l := v.Length()
	v.X /= l
	v.Y /= l
	v.Z /= l
}
