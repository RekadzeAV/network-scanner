package gui

import "testing"

// TestSpacingScaleMonotonic — шкала отступов строго возрастает (RD-DS-01).
func TestSpacingScaleMonotonic(t *testing.T) {
	for i := 1; i < len(spacingScale); i++ {
		if spacingScale[i] <= spacingScale[i-1] {
			t.Fatalf("spacingScale не монотонна: %v", spacingScale)
		}
	}
}

// TestRadiusScaleMonotonic — шкала радиусов строго возрастает (RD-DS-03).
func TestRadiusScaleMonotonic(t *testing.T) {
	for i := 1; i < len(radiusScale); i++ {
		if radiusScale[i] <= radiusScale[i-1] {
			t.Fatalf("radiusScale не монотонна: %v", radiusScale)
		}
	}
}

// TestTypographyScaleMonotonic — лестница текста строго возрастает (RD-DS-02).
func TestTypographyScaleMonotonic(t *testing.T) {
	for i := 1; i < len(typographyScale); i++ {
		if typographyScale[i] <= typographyScale[i-1] {
			t.Fatalf("typographyScale не монотонна: %v", typographyScale)
		}
	}
}

// TestTokenValues — канонические значения шкалы (совместимость с theme.Size()).
func TestTokenValues(t *testing.T) {
	if SpacingSM != 8 || SpacingMD != 12 || SpacingLG != 16 || SpacingXL != 24 {
		t.Fatalf("spacing токены не соответствуют шкале: %v/%v/%v/%v",
			SpacingSM, SpacingMD, SpacingLG, SpacingXL)
	}
	if RadiusSM != 4 || RadiusMD != 8 || RadiusLG != 12 {
		t.Fatalf("radius токены не соответствуют шкале: %v/%v/%v", RadiusSM, RadiusMD, RadiusLG)
	}
	if TextCaption != 11 || TextBody != 14 || TextHeading != 24 {
		t.Fatalf("typography токены не соответствуют theme.Size(): %v/%v/%v",
			TextCaption, TextBody, TextHeading)
	}
}

// TestPadRadiusHelpers — хелперы возвращают значение токена без искажений.
func TestPadRadiusHelpers(t *testing.T) {
	if pad(SpacingMD) != SpacingMD {
		t.Fatalf("pad(SpacingMD)=%v, want %v", pad(SpacingMD), SpacingMD)
	}
	if radius(RadiusMD) != RadiusMD {
		t.Fatalf("radius(RadiusMD)=%v, want %v", radius(RadiusMD), RadiusMD)
	}
}