package validate

func ErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func IsPhysical(err error) bool {
	switch err {
	case ErrPressureRatio, ErrInletTemp, ErrCompressorEff, ErrTurbineEff, ErrGamma, ErrTIT:
		return true
	default:
		return false
	}
}

func BoundarySummary(in Input) []string {
	var out []string
	if in.RP <= 1 {
		out = append(out, "rp<=1")
	}
	if in.Gamma <= 1 {
		out = append(out, "gamma<=1")
	}
	if in.T1 <= 0 {
		out = append(out, "T1<=0")
	}
	if in.EtaC != 0 && (in.EtaC <= 0 || in.EtaC > 1) {
		out = append(out, "etaC out of (0,1]")
	}
	if in.EtaT != 0 && (in.EtaT <= 0 || in.EtaT > 1) {
		out = append(out, "etaT out of (0,1]")
	}
	if in.T3 != 0 && in.T3 <= 0 {
		out = append(out, "T3<=0")
	}
	return out
}
