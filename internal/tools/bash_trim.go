package tools

// TrimBashOutput retalla la sortida d'una ordre com l'eina bash: cap i cua
// fins a MaxOutputChars, i la sortida sencera desada a .gregal/out perquè el
// model la pugui llegir. La fa servir el bash de l'agent quan l'ordre passa
// pel magatzem de processos (internal/procs).
func TrimBashOutput(dir, s string) string {
	return retallaCapICua(s, MaxOutputChars, func(full string) string {
		return desaSortida(dir, "bash", full)
	})
}
