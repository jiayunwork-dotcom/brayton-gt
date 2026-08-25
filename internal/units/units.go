package units

func KelvinToCelsius(k float64) float64 { return k - 273.15 }

func CelsiusToKelvin(c float64) float64 { return c + 273.15 }

func JperKgToKJperKg(j float64) float64 { return j / 1000.0 }

func KJperKgToJperKg(kj float64) float64 { return kj * 1000.0 }
