package main

import (
	"fmt"
	"math"
)

type Input struct {
	StarTempK float64 `json:"star_temp_k"`
	WavelengthNm float64 `json:"wavelength_nm"`
	VelocityKmS float64 `json:"velocity_km_s"`
	MetallicityDex float64 `json:"metallicity_dex"`
}
type Result struct {
	WienPeakNm float64 `json:"wien_peak_nm"`
	DopplerShiftNm float64 `json:"doppler_shift_nm"`
	ObservedWavelengthNm float64 `json:"observed_wavelength_nm"`
	SpectralClassIndex float64 `json:"spectral_class_index"`
	MetalFractionProxy float64 `json:"metal_fraction_proxy"`
}

func round4(x float64) float64 { return math.Round(x*10000) / 10000 }

func compute(in Input) (Result, error) {
	star_temp_k := in.StarTempK
	wavelength_nm := in.WavelengthNm
	velocity_km_s := in.VelocityKmS
	metallicity_dex := in.MetallicityDex
	if star_temp_k < 2000 || star_temp_k > 40000 || wavelength_nm < 100 || wavelength_nm > 2000 || velocity_km_s < -1000 || velocity_km_s > 1000 || metallicity_dex < -3 || metallicity_dex > 1 {
		return Result{}, fmt.Errorf("input out of range")
	}
	wien_peak_nm := (2898000.0 / star_temp_k)
	doppler_shift_nm := (wavelength_nm * velocity_km_s / 299792.458)
	observed_wavelength_nm := (wavelength_nm + doppler_shift_nm)
	spectral_class_index := (star_temp_k / 1000.0)
	metal_fraction_proxy := ((metallicity_dex + 3.0) * 25.0)
	return Result{round4(wien_peak_nm), round4(doppler_shift_nm), round4(observed_wavelength_nm), round4(spectral_class_index), round4(metal_fraction_proxy)}, nil
}

func demoInput() Input { return Input{5800, 656.3, 120, -0.2} }
