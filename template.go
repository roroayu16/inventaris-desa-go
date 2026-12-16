package main

import (
	"html/template"
	"net/http"
	"path/filepath"
)

type TemplateData struct {
	ActivePage string
	Flash      *Flash
	Data       interface{}
	User       *User
}

func renderTemplate(
	w http.ResponseWriter,
	r *http.Request,
	filename string,
	activePage string,
	data interface{},
) {
	appDir, err := getAppDir()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	templateDir := filepath.Join(appDir, "templates")

	tmpl, err := template.ParseFiles(
		filepath.Join(templateDir, filename),
		filepath.Join(templateDir, "partials/navbar.html"),
		filepath.Join(templateDir, "partials/footer.html"),
		filepath.Join(templateDir, "partials/flash.html"),
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var currentUser *User

	user, err := getCurrentUser(r)
	if err == nil {
		currentUser = &user
	}

	page := TemplateData{
		ActivePage: activePage,
		Flash:      GetFlash(r, w),
		Data:       data,
		User:       currentUser,
	}

	err = tmpl.Execute(w, page)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
