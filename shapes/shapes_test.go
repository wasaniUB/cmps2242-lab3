package main

import (
	"testing"
)

func TestArea(t *testing.T) {
	test := []struct {
		name     string
		shape    interface{ Area() float64 }
		expected float64
	}{
		{"Rectangle", Rectangle{Width: 4, Height: 5}, 20},
		{"Circle", Circle{Radius: 3}, 28.274333882308138},
		{"Triangle", Triangle{Base: 4, Height: 5}, 10},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.shape.Area(); got != tt.expected {
				t.Errorf("Area() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestPerimeter(t *testing.T) {
	test := []struct {
		name     string
		shape    interface{ Perimeter() float64 }
		expected float64
	}{
		{"Rectangle", Rectangle{Width: 4, Height: 5}, 18},
		{"Circle", Circle{Radius: 3}, 18.84955592153876},
		{"Triangle", Triangle{Base: 4, Height: 5}, 12},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.shape.Perimeter(); got != tt.expected {
				t.Errorf("Perimeter() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestScale(t *testing.T) {
	test := []struct {
		name           string
		shape          interface{ Scale(factor float64) }
		factor         float64
		expectedArea   float64
		expectedWidth  float64
		expectedHeight float64
		expectedRadius float64
		expectedBase   float64
	}{
		{"Rectangle", &Rectangle{Width: 4, Height: 5}, 2, 80, 8, 10, 0, 0},
		{"Circle", &Circle{Radius: 3}, 2, 113.09733552923255, 0, 0, 6, 0},
		{"Triangle", &Triangle{Base: 4, Height: 5}, 2, 40, 0, 10, 0, 8},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			tt.shape.Scale(tt.factor)
			if got := tt.shape.(interface{ Area() float64 }).Area(); got != tt.expectedArea {
				t.Errorf("Area() after scaling = %v, want %v", got, tt.expectedArea)
			}

			switch s := tt.shape.(type) {
			case *Rectangle:
				if s.Width != tt.expectedWidth || s.Height != tt.expectedHeight {
					t.Errorf("Rectangle fields after scaling = (%v,%v), want (%v,%v)", s.Width, s.Height, tt.expectedWidth, tt.expectedHeight)
				}
			case *Circle:
				if s.Radius != tt.expectedRadius {
					t.Errorf("Circle Radius after scaling = %v, want %v", s.Radius, tt.expectedRadius)
				}
			case *Triangle:
				if s.Base != tt.expectedBase || s.Height != tt.expectedHeight {
					t.Errorf("Triangle fields after scaling = (%v,%v), want (%v,%v)", s.Base, s.Height, tt.expectedBase, tt.expectedHeight)
				}
			}
		})
	}
}
