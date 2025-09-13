package generator

type dictionary map[string][]byte

const (
	lowerCase = "abcdefghijklmnopqrstuvwxyz"
	upperCase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits    = "1234567890"
	symbols   = `!@$&*_-.,#%'()+/:;<=>?[\]^{|}~`
)
