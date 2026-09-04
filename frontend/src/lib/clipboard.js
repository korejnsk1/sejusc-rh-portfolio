// navigator.clipboard só existe em contexto seguro (HTTPS ou localhost) —
// em HTTP puro (comum numa rede interna sem certificado) o objeto nem
// existe, e chamar .writeText nele estoura na hora. document.execCommand
// ("copy") é uma API antiga/depreciada, mas funciona em qualquer contexto
// como fallback — só exige que o texto esteja selecionado num campo
// editável no momento da chamada.
export async function copyToClipboard(text) {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      // cai pro fallback abaixo (ex.: permissão negada)
    }
  }

  const textarea = document.createElement("textarea")
  textarea.value = text
  textarea.setAttribute("readonly", "")
  textarea.style.position = "fixed"
  textarea.style.opacity = "0"
  textarea.style.pointerEvents = "none"
  document.body.appendChild(textarea)
  textarea.focus()
  textarea.select()

  let ok = false
  try {
    ok = document.execCommand("copy")
  } catch {
    ok = false
  }
  document.body.removeChild(textarea)
  return ok
}
