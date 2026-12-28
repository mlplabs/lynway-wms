package users

import "golang.org/x/crypto/bcrypt"

func HashOptionalPassword(raw *string) (*string, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(*raw), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	res := string(hash)
	return &res, nil
}
