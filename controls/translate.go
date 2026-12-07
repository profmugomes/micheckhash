// Copyright (c) 2024-2026 Murilo Gomes <profmugomes.com.br>. All Rights Reserved.

// Licensed under the PolyForm Strict License 1.0.0.
// See LICENSE.md for details.

package controls

import "github.com/profmugomes/mglang/v3"

func LoadTranslations() {
	lang := mglang.GetLang()
	if lang == "pt" {
		mglang.Set("File", "Arquivo")
		mglang.Set("Save", "Salvar")
		mglang.Set("Hash Type", "Tipo de Hash")
		mglang.Set("Select file", "Selecione o arquivo")
		mglang.Set("Generate Hash", "Gerar Hash")
		mglang.Set("Success!", "Sucesso!")
		mglang.Set("Different!", "Diferente")
		mglang.Set("Tools", "Ferramentas")
		mglang.Set("About", "Sobre")
		mglang.Set("Check Update", "Verificar Atualização")
		mglang.Set("Support MiCheckHash", "Apoie MiCheckHash")
		mglang.Set("About MiCheckHash", "Sobre MiCheckHash")
		mglang.Set("Type/Paste the Hash", "Digite/Cole o Hash")
		mglang.Set("Check Now", "Verificar Agora")
		mglang.Set("Verifying Hash... Please wait!", "Verificando Hash... Aguarde!")
		mglang.Set("Generating Hash... Please wait!", "Gerando Hash... Aguarde!")
		mglang.Set("File created successfully!", "Arquivo criado com sucesso!")
	}
}

func T(key string, args ...any) string {
	return mglang.T(key, args...)
}
