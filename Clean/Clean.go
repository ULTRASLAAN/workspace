package Clean

// CleanWorkSpace parcourt l'espace de travail et remplace tous les objets par nil.
// Entrée: pointeur vers [][]*string
// Sortie: même pointeur après nettoyage
func CleanWorkSpace(workspace *[][]*string) *[][]*string {
	if workspace == nil || *workspace == nil {
		return workspace
	}
	for i := range *workspace {
		row := (*workspace)[i]
		for j := range row {
			row[j] = nil
		}
	}
	return workspace
}
