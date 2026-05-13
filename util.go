package main

func ToByteArr(bs ...byte) []byte {
	return bs
}

func IsNum(b byte) bool {
	return b >= '0' && b <= '9'
}

func IsOperator(b byte) bool {
	if b == '+' || b == '-' || b == '*' || b == '/' {
		return true
	}
	return false
}
