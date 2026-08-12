const HOUR = 60 * 60 * 1000
const DAY = 24 * HOUR

function agoISO(ms) {
  return new Date(Date.now() - ms).toISOString()
}

export const seedHistory = [
  {
    id: 1,
    type: "employee_added",
    title: "Novo funcionário cadastrado",
    description: "Bruno Henrique Silva foi adicionado ao quadro de Tecnologia da Informação.",
    actor: "Ana Beatriz Souza",
    timestamp: agoISO(45 * 60 * 1000),
  },
  {
    id: 2,
    type: "login",
    title: "Login realizado",
    description: "Acesso ao sistema via CPF.",
    actor: "Patrícia Almeida",
    timestamp: agoISO(3 * HOUR),
  },
  {
    id: 3,
    type: "employee_updated",
    title: "Dados de funcionário atualizados",
    description: "Telefone de contato de Fernanda Oliveira foi atualizado.",
    actor: "Patrícia Almeida",
    timestamp: agoISO(5 * HOUR),
  },
  {
    id: 4,
    type: "frequency",
    title: "Frequência do dia fechada",
    description: "Fechamento da frequência de 128 servidores.",
    actor: "Sistema",
    timestamp: agoISO(1 * DAY + 2 * HOUR),
  },
  {
    id: 5,
    type: "access_recovery",
    title: "Solicitação de recuperação de acesso",
    description: "Pedido de recuperação enviado para análise da equipe de TI.",
    actor: "Carlos Eduardo Lima",
    timestamp: agoISO(1 * DAY + 6 * HOUR),
  },
  {
    id: 6,
    type: "employee_added",
    title: "Novo funcionário cadastrado",
    description: "Camila Ferreira foi adicionada ao quadro do Jurídico.",
    actor: "Ana Beatriz Souza",
    timestamp: agoISO(2 * DAY),
  },
  {
    id: 7,
    type: "employee_updated",
    title: "Cargo atualizado",
    description: "Marcos Vinícius Rocha foi promovido a Assistente Financeiro.",
    actor: "Patrícia Almeida",
    timestamp: agoISO(2 * DAY + 4 * HOUR),
  },
  {
    id: 8,
    type: "logout",
    title: "Sessão encerrada",
    description: "Logout manual do sistema.",
    actor: "Rafael Nascimento",
    timestamp: agoISO(3 * DAY),
  },
  {
    id: 9,
    type: "employee_removed",
    title: "Funcionário desligado",
    description: "Desligamento de servidor registrado no setor de Atendimento ao Público.",
    actor: "Ana Beatriz Souza",
    timestamp: agoISO(4 * DAY + 3 * HOUR),
  },
  {
    id: 10,
    type: "frequency",
    title: "Frequência do dia fechada",
    description: "Fechamento da frequência de 124 servidores.",
    actor: "Sistema",
    timestamp: agoISO(5 * DAY),
  },
  {
    id: 11,
    type: "login",
    title: "Login realizado",
    description: "Acesso ao sistema via CPF.",
    actor: "João Pedro Santos",
    timestamp: agoISO(6 * DAY + 1 * HOUR),
  },
  {
    id: 12,
    type: "employee_added",
    title: "Novo funcionário cadastrado",
    description: "Juliana Costa foi adicionada ao quadro de Assistência Social.",
    actor: "Patrícia Almeida",
    timestamp: agoISO(7 * DAY),
  },
]
