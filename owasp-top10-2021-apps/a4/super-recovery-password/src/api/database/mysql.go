package database

import (
	"api/types"
	"api/utils"
	"database/sql"
	"errors"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

func OpenDatabaseConnection() (*sql.DB, error) {

	databaseEndpoint := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s",
		os.Getenv("MYSQL_USER"),
		os.Getenv("MYSQL_PASSWORD"),
		os.Getenv("MYSQL_HOST"),
		os.Getenv("MYSQL_PORT"),
		os.Getenv("MYSQL_DATABASE"),
	)

	db, err := sql.Open("mysql", databaseEndpoint)
	if err != nil {
		return nil, err
	}

	db.SetMaxIdleConns(0)
	db.SetMaxOpenConns(40)
	return db, nil
}

func UserOrEmailExists(login, email string) (bool, error) {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return true, err // Retorna true para evitar criação acidental
	}
	defer db.Close()

	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM Users WHERE Login = ? OR Email = ?)"
	err = db.QueryRow(query, login, email).Scan(&exists)
	if err != nil {
		return true, err
	}

	return exists, nil
}

func CreateUnverifiedUser(login, email, hashedPassword, token string) error {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return err
	}
	defer db.Close()

	// O token já foi gerado e enviado, apenas o inserimos no banco.
	query := `
        INSERT INTO Users (Login, Password, Email, ConfirmationToken, Status) 
        VALUES (?, ?, ?, ?, 'pending')
    `
	_, err = db.Exec(query, login, hashedPassword, email, token)
	if err != nil {
		return fmt.Errorf("could not insert user: %v", err)
	}

	// Agora a função só retorna um erro, não mais o token.
	return nil
}

//Cria um usuario não verificado no banco porem se o usuario não for verificado o que acontece ? Quando fazer o login exibir que o usuario
//necessita fazer a verificaçào para ativar a conta ?
//Ou
// O token vai ter validade se não confirmar em x minutos a conta não vai se criada?

func ActivateUserWithToken(login, token string) error {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return err
	}
	defer db.Close()

	// Procura o usuário com o token e status pendente
	query := `
        UPDATE Users 
        SET Status = 'active', ConfirmationToken = NULL 
        WHERE Login = ? AND ConfirmationToken = ? AND Status = 'pending'
    `
	result, err := db.Exec(query, login, token)
	if err != nil {
		return err
	}

	// Verifica se alguma linha foi de fato alterada
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("invalid token or user already verified")
	}

	return nil
}

func ChangePassword(login string, password string, repeatPassword string) error {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return err
	}
	defer db.Close()

	userExists, err := CheckUserExists(login)
	if err != nil {
		return err
	}
	if !userExists {
		return errors.New("user does not exist")
	}

	passwordHashed, err := utils.HashPassword(password)
	if err != nil {
		return err
	}

	_, err = db.Query("UPDATE Users SET Password = ? WHERE Login = ?", passwordHashed, login)
	if err != nil {
		return err
	}

	return nil
}

func GenerateRecoveryToken(login string) (string, error) {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return "", err
	}
	defer db.Close()

	// Garante que usuário existe
	userExists, err := CheckUserExists(login)
	if err != nil {
		return "", fmt.Errorf("erro ao verificar usuário: %w", err)
	}
	if !userExists {
		return "", errors.New("usuário não encontrado")
	}

	// Gera token
	token, err := utils.GenerateToken()
	if err != nil {
		return "", err
	}

	// Salva no banco
	_, err = db.Exec("UPDATE Users SET RecoveryToken = ? WHERE Login = ?", token, login)
	if err != nil {
		return "", err
	}

	return token, nil
}

func GetUserByToken(token string) (types.RecoveryEmail, error) {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return types.RecoveryEmail{}, err
	}
	defer db.Close()

	row := db.QueryRow("SELECT Login, Email FROM Users WHERE RecoveryToken = ?", token)

	recoveryEmail := types.RecoveryEmail{}
	err = row.Scan(&recoveryEmail.Login, &recoveryEmail.Email)
	if err != nil {
		return types.RecoveryEmail{}, err
	}

	return recoveryEmail, nil
}

func ResetPasswordByToken(token, newPassword string) error {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return err
	}
	defer db.Close()

	// Pega usuário pelo token
	row := db.QueryRow("SELECT Login FROM Users WHERE RecoveryToken = ?", token)
	var login string
	err = row.Scan(&login)
	if err != nil {
		return errors.New("token inválido ou expirado")
	}

	// Hash da nova senha
	passwordHashed, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// Atualiza senha e limpa token
	_, err = db.Exec("UPDATE Users SET Password = ?, RecoveryToken = NULL WHERE Login = ?", passwordHashed, login)
	if err != nil {
		return err
	}

	return nil
}

func RegisterUser(login string, password string, email string) (bool, error) {

	db, err := OpenDatabaseConnection()
	if err != nil {
		return false, err
	}
	defer db.Close()

	userExists, err := CheckUserExists(login)
	if userExists {
		return false, err
	}

	emailExists, err := CheckEmailExists(email)
	if emailExists {
		return false, err
	}

	passwordHashed, err := utils.HashPassword(password)
	if err != nil {
		return false, err
	}

	result, err := db.Query("INSERT INTO Users (Login, Password, Email) VALUES (?, ?, ?)", login, passwordHashed, email)
	if err != nil {
		return false, err
	}
	defer result.Close()

	return true, nil
}

func LoginUser(login string, password string) (bool, error) {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return false, err
	}
	defer db.Close()

	// MODIFICADO: Adiciona a verificação de status no login
	row := db.QueryRow("SELECT Password FROM Users WHERE Login = ? AND Status = 'active'", login)

	var hashedPassword string
	err = row.Scan(&hashedPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, errors.New("user not found or not active")
		}
		return false, err
	}

	err = CheckUserPassword(password, hashedPassword)
	if err != nil {
		return false, err // Senha incorreta
	}

	return true, nil
}

func UserEmail(login string) (types.RecoveryEmail, error) {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return types.RecoveryEmail{}, err
	}
	defer db.Close()

	userExists, err := CheckUserExists(login)
	if !userExists {
		return types.RecoveryEmail{}, err
	}

	row := db.QueryRow("SELECT Login, Email FROM Users WHERE Login = ?", login)

	recoveryEmail := types.RecoveryEmail{}
	err = row.Scan(&recoveryEmail.Login, &recoveryEmail.Email)
	if err != nil {
		return types.RecoveryEmail{}, err
	}

	return recoveryEmail, nil
}

func CheckUserExists(login string) (bool, error) {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return false, err
	}
	defer db.Close()

	result, err := db.Query("SELECT * FROM Users WHERE Login = ?", login)
	if err != nil {
		return false, err
	}
	defer result.Close()

	if !result.Next() {
		err = errors.New("Error: User not found!")
		return false, err
	}
	return true, nil
}

func CheckEmailExists(email string) (bool, error) {
	db, err := OpenDatabaseConnection()
	if err != nil {
		return false, err
	}
	defer db.Close()

	result, err := db.Query("SELECT * FROM Users WHERE Email = ?", email)
	if err != nil {
		return false, err
	}
	defer result.Close()

	if !result.Next() {
		err = errors.New("Error: Email not found!")
		return false, err
	}
	return true, nil
}

func CheckUserPassword(password string, hashedPassword string) error {
	hashedPass := []byte(hashedPassword)

	err := utils.ComparePassword(password, hashedPass)
	if err != nil {
		return err
	}

	return nil
}

// mysql.go

// initUsers popula o banco de dados com usuários de teste se eles ainda não existirem.
// Define o status deles como 'active' por padrão.
func initUsers(db *sql.DB) error {
	// Lista de usuários para criar
	users := []string{
		"admin",
		"thiago",
		"teste",
		"joana",
		"roberto",
		"estag",
		"marleda",
		"junior",
		"maria",
	}

	// Prepara a query uma vez para ser usada no loop
	// Usamos INSERT IGNORE para não dar erro caso o usuário já exista (baseado nas chaves UNIQUE Login/Email)
	stmt, err := db.Prepare("INSERT IGNORE INTO Users (Login, Password, Email, Status) VALUES (?, ?, ?, 'active')")
	if err != nil {
		return fmt.Errorf("failed to prepare statement for initUsers: %w", err)
	}
	defer stmt.Close()

	fmt.Println("[*] Seeding initial users...")
	for _, u := range users {
		// A senha será o próprio nome de usuário (ex: user 'admin', pass 'admin')
		hashPassword, err := utils.HashPassword(u)
		if err != nil {
			fmt.Printf("Error hashing password for user %s: %v\n", u, err)
			continue // Pula para o próximo usuário em caso de erro
		}

		// Cria um e-mail de exemplo para cada usuário
		email := fmt.Sprintf("%s@example.com", u)

		// Executa a inserção
		_, err = stmt.Exec(u, string(hashPassword), email)
		if err != nil {
			fmt.Printf("Error inserting user %s: %v\n", u, err)
			// Continua tentando inserir os outros usuários
		}
	}
	fmt.Println("[*] User seeding complete.")
	return nil
}

func InitDatabase() error {
	dbConn, err := OpenDatabaseConnection()
	if err != nil {
		return fmt.Errorf("OpenDBConnection error: %w", err)
	}

	defer dbConn.Close()

	// MODIFICADO: Atualiza a estrutura da tabela Users
	queryCreate := `
    CREATE TABLE IF NOT EXISTS Users (
        ID INT NOT NULL AUTO_INCREMENT, 
        Login VARCHAR(20) UNIQUE, 
        Password VARCHAR(80), 
        Email VARCHAR(80) UNIQUE,
        RecoveryToken VARCHAR(200),
        ConfirmationToken VARCHAR(200),
        Status VARCHAR(20) DEFAULT 'pending',
        PRIMARY KEY (ID)
    );`

	_, err = dbConn.Exec(queryCreate)
	if err != nil {
		return fmt.Errorf("InitDatabase (create table) error: %w", err)
	}

	return nil
}
