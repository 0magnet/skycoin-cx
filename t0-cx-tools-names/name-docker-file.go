package main

import (
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

// DockerFileNamesReadFof returns a row for every Docker file of a repository, in the folders
// that RepositorySourceFilesWalk visits.
func DockerFileNamesReadFof(repository NameRepositoryName, root string) ([]NameRow, error) {
	var rows []NameRow
	err := filepath.WalkDir(root, func(fullPath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if fullPath != root && NameDirectorySkipCheckFof(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		fileName := strings.ToLower(entry.Name())
		if fileName != "dockerfile" && !strings.HasPrefix(fileName, "dockerfile.") && !strings.HasSuffix(fileName, ".dockerfile") {
			return nil
		}
		relativePath, err := filepath.Rel(root, fullPath)
		if err != nil {
			return err
		}
		rows = append(rows, NameRow{NameRowRepository: repository, NameRowLanguage: NameLanguageDocker, NameRowFile: NameFilePathText(filepath.ToSlash(relativePath)), NameRowLine: 1, NameRowColumn: 1, NameRowDeclaredName: NameDeclaredIdentifier(entry.Name()), NameRowDeclarationType: "docker_file"})
		return nil
	})
	return rows, err
}

// NameCheckDockerFileFindingReadFof returns why a Docker file breaks rule R28, or "".
func NameCheckDockerFileFindingReadFof(row NameRow) NameFindingText {
	if path.Dir(string(row.NameRowFile)) != "docker" {
		return "Docker file outside of docker/, R28"
	}
	if imageName, found := strings.CutSuffix(string(row.NameRowDeclaredName), ".dockerfile"); !found || imageName == "" {
		return "Docker file not named IMAGE.dockerfile, R28"
	}
	return ""
}
