package tools

// Carpetes de dependències: entorns de Python, paquets de node i memòries
// cau que es tornen a generar amb una ordre (pip install, npm install).
//
// Abans cada eina en tenia la seva llista, i les que no en tenien cap hi
// entraven: un .venv sense .gitignore omplia la foto per desfer canvis
// (gitcheckpoint.go) fins a «massa fitxers nous sense ignorar», i cada foto
// el copiava a .git/objects; la colla en copiava un per constructor a la
// carpeta temporal; grep i glob s'hi aturaven pel límit de fitxers.
var carpetesDependencies = map[string]bool{
	".venv": true, "venv": true, "node_modules": true, "__pycache__": true,
	".tox": true, ".nox": true, ".mypy_cache": true, ".pytest_cache": true,
	".ruff_cache": true, ".gradle": true, ".next": true, ".nuxt": true,
	"site-packages": true, ".eggs": true,
}

// CarpetaDependencies diu si una carpeta (pel nom) és de dependències.
func CarpetaDependencies(nom string) bool { return carpetesDependencies[nom] }

// excloureDependencies són els pathspecs de git que deixen fora aquestes
// carpetes a qualsevol nivell. Funcionen encara que la carpeta ja sigui
// ignorada (cosa que no passa amb una exclusió literal: vegeu addPathspec).
func excloureDependencies() []string {
	out := make([]string, 0, len(carpetesDependencies))
	for nom := range carpetesDependencies {
		out = append(out, ":(exclude,glob)**/"+nom+"/**")
	}
	return out
}
