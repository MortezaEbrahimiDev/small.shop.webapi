package repo

import (
	"golang.org/x/crypto/bcrypt"
	"small.shop.webapi/internal/models"
)

func CreateUser(user *models.User) error {

	hashed, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	user.Password = string(hashed)

	query := `Insert into User(username,firstname,lastname,phonenumber,password) 
			Values(?,?,?,?,?,?)`

	result, err := DB.Exec(query, user.Username, user.FirstName, user.LastName, user.Phonenumber, user.Password)
	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()

	user.ID = int(id)
	return nil
}

func GetUserByUsername(username string) (*models.User, error) {
	user := &models.User{}
	query := `Select id,username,firstname,lastname,phonenumber,password,createdatetime from User where Username=?`
	err := DB.Get(user, query, username)
	if err != nil {
		return nil, err
	}
	return user, nil

}

func AssignRoleToUser(userId int, roleId int) error {
	query := `insert into userrole (userid,roleid) values(?,?)`
	_, err := DB.Exec(query, userId, roleId)
	if err != nil {
		return err
	}
	return nil
}

func GetUserRoles(userId int) ([]models.Role, error) {
	roles := []models.Role{}
	query := `ُSelect r.id,r.title,r.description from Role r inner join userrole ur on ur.roleid=r.id where ur.userid=?`
	err := DB.Select(&roles, query, userId)

	if err != nil {
		return roles, err
	}
	return roles, nil
}
