package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int
	Username string
	Nama     string
	Peran    string
}

func handlerLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		renderTemplate(w, "login.html", nil)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form tidak valid", http.StatusBadRequest)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	var id int
	var hash, nama, peran string
	err := db.QueryRow(`SELECT id_pengguna,password_hash,nama_lengkap,peran
        FROM pengguna WHERE username=?`, username).Scan(&id, &hash, &nama, &peran)

	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		logActivity("LOGIN gagal: " + username)
		renderTemplate(w, "login.html", map[string]string{
			"Error": "Username atau password salah",
		})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name: "user_id", Value: fmt.Sprint(id), Path: "/", HttpOnly: true,
	})
	logActivity("LOGIN sukses: " + username)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func currentUser(r *http.Request) (*User, error) {
	c, err := r.Cookie("user_id")
	if err != nil {
		return nil, err
	}
	var u User
	err = db.QueryRow(`SELECT id_pengguna,username,nama_lengkap,peran
        FROM pengguna WHERE id_pengguna=?`, c.Value).
		Scan(&u.ID, &u.Username, &u.Nama, &u.Peran)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func logActivity(msg string) {
	f, err := os.OpenFile("output/activity.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "[%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
}
