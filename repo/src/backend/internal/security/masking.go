package security

func MaskPhone(value string) string {
	if len(value) <= 7 {
		return "****"
	}
	return value[:3] + "****" + value[len(value)-4:]
}

func MaskIDNumber(value string) string {
	if len(value) <= 6 {
		return "******"
	}
	return value[:3] + "********" + value[len(value)-3:]
}
