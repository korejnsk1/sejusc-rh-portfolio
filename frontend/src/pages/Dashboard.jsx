import { toast } from "sonner"
import { CheckCircle2, XCircle, Loader2 } from "lucide-react"
import { Button } from "../components/ui/Button"

export function Dashboard() {
  function handlePromiseToast() {
    const fakeRequest = new Promise((resolve, reject) => {
      setTimeout(() => (Math.random() > 0.3 ? resolve() : reject()), 1500)
    })

    toast.promise(fakeRequest, {
      loading: "Salvando...",
      success: "Registro salvo com sucesso.",
      error: "Falha ao salvar o registro.",
    })
  }

  return (
    <section>
      <p>
        Estrutura base do frontend com React + Vite, ícones Lucide, roteamento
        (react-router-dom) e notificações (Sonner).
      </p>

      <div style={{ display: "flex", gap: 12, marginTop: 20 }}>
        <Button
          variant="secondary"
          icon={CheckCircle2}
          onClick={() => toast.success("Operação concluída com sucesso.")}
        >
          Toast de sucesso
        </Button>

        <Button
          variant="danger"
          icon={XCircle}
          onClick={() => toast.error("Algo deu errado.")}
        >
          Toast de erro
        </Button>

        <Button variant="secondary" icon={Loader2} onClick={handlePromiseToast}>
          Toast de promise
        </Button>
      </div>
    </section>
  )
}
