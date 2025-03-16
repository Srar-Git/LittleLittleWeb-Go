package main

import "golang.org/x/crypto/bcrypt"

func main() {
	p := "123456"
	up := "123456"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(up), bcrypt.DefaultCost)
	err := VerifyPassword(p, string(hashedPassword))
	if err != nil {
		println("err: ", err.Error())
	}
}
func VerifyPassword(password, hashedPassword string) error {
	println(hashedPassword)
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

}
