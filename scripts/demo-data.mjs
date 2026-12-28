// demo-data.mjs: popula o sistema com dados fictícios pela própria API (os campos sensíveis passam
// pela mesma criptografia por campo da produção). Pessoas, CPFs, setores e valores são inventados.
//
// Uso (com o sistema no ar e um admin semeado pelo .env):
//   node scripts/demo-data.mjs http://localhost:8081 <CPF do admin> <senha do admin>
// No primeiro acesso, o script troca a senha do admin por ela mesma + "!" se o sistema exigir
// e aceita o termo de uso, para a conta ficar pronta para entrar.

const [base = "http://localhost:8081", cpf, senha] = process.argv.slice(2);
if (!cpf || !senha) {
  console.error("uso: node scripts/demo-data.mjs <url do frontend> <CPF do admin> <senha do admin>");
  process.exit(1);
}

let seed = 7;
const rand = () => ((seed = (seed * 1103515245 + 12345) % 2 ** 31) / 2 ** 31);
const pick = (arr) => arr[Math.floor(rand() * arr.length)];
const int = (a, b) => a + Math.floor(rand() * (b - a + 1));

function makeCpf() {
  const d = Array.from({ length: 9 }, () => int(0, 9));
  for (const n of [9, 10]) {
    const s = d.slice(0, n).reduce((acc, v, i) => acc + v * (n + 1 - i), 0);
    d.push(((s * 10) % 11) % 10);
  }
  const c = d.join("");
  return `${c.slice(0, 3)}.${c.slice(3, 6)}.${c.slice(6, 9)}-${c.slice(9)}`;
}
const pad = (n) => String(n).padStart(2, "0");
const date = (y, m, d) => `${y}-${pad(m)}-${pad(d)}`;
const phone = () => `(00) 9${int(1000, 9999)}-${int(1000, 9999)}`;

let token;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function api(method, path, body) {
  let res;
  // A API limita as requisições por IP (RATE_LIMIT_RPM): no 429, espera e repete.
  for (let attempt = 0; attempt < 30; attempt++) {
    res = await fetch(`${base}/api${path}`, {
      method,
      headers: { "Content-Type": "application/json", ...(token ? { Authorization: `Bearer ${token}` } : {}) },
      body: body ? JSON.stringify(body) : undefined,
    });
    if (res.status !== 429) break;
    await sleep((Number(res.headers.get("Retry-After")) || 2) * 1000);
  }
  const json = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(`${method} ${path} → ${res.status} ${JSON.stringify(json)}`);
  return json.data ?? json;
}

async function login(pass) {
  token = (await api("POST", "/auth/login", { cpf, senha: pass })).access_token;
}

await login(senha);
const me = await api("GET", "/auth/me");
if (me.primeiro_acesso) {
  await api("PUT", "/auth/senha", { senha_atual: senha, senha_nova: `${senha}!` });
  await login(`${senha}!`);
  console.log(`Senha do admin trocada no primeiro acesso: agora é ${senha}!`);
}
if (!me.termo_aceito) await api("POST", "/auth/aceitar-termo");

const existing = await api("GET", "/funcionarios?limit=1");
if ((existing.items ?? existing).length) {
  console.log("Já há funcionários cadastrados: a demonstração não foi aplicada.");
  process.exit(0);
}

const setorNomes = ["Gabinete", "Recursos Humanos", "Tecnologia da Informação", "Assessoria Jurídica", "Comunicação", "Financeiro", "Protocolo", "Ouvidoria"];
const setores = [];
for (const nome of setorNomes) setores.push({ nome, id: (await api("POST", "/setores", { nome })).id });

const first = ["Ana", "Bruno", "Carla", "Daniel", "Elisa", "Fábio", "Gabriela", "Henrique", "Isabela", "João", "Larissa", "Marcelo", "Natália", "Otávio", "Paula", "Renato", "Sabrina", "Tiago", "Vanessa", "Wesley", "Yara", "Caio", "Débora", "Eduardo", "Fernanda", "Gustavo", "Helena", "Igor"];
const last = ["Almeida", "Barbosa", "Cardoso", "Duarte", "Esteves", "Freitas", "Gomes", "Lacerda", "Martins", "Nogueira", "Pereira", "Queiroz", "Ribeiro", "Siqueira", "Teixeira", "Vasconcelos"];
const cargos = ["Analista Administrativo", "Assistente Administrativo", "Técnico de Nível Médio", "Assessor Técnico", "Coordenador", "Gerente", "Advogado", "Contador", "Jornalista"];
const used = new Set();
const person = () => {
  let n;
  do n = `${pick(first)} ${pick(last)} ${pick(last)}`; while (used.has(n));
  used.add(n);
  return n;
};

const thisYear = new Date().getFullYear();
let funcionarios = 0;
for (let i = 0; i < 36; i++) {
  const setor = setores[i % setores.length];
  const status = i % 11 === 0 ? "ferias" : i % 17 === 0 ? "afastado" : "ativo";
  const admissao = date(int(2008, thisYear - 1), int(1, 12), int(1, 28));
  const { id } = await api("POST", "/funcionarios", {
    nome: person(), matricula: String(100000 + i * 37), vinculo: i % 4 === 0 ? "comissionado" : "efetivo",
    cargo: pick(cargos), setor_id: setor.id, status,
    horario_entrada: "08:00:00", horario_saida: "14:00:00", carga_horaria: "30h semanais",
    cpf: makeCpf(), telefone: phone(), endereco: `Rua das Acácias, ${int(10, 999)}`,
    data_nascimento: date(int(1965, 2000), int(1, 12), int(1, 28)), data_admissao: admissao,
    sexo: pick(["Feminino", "Masculino"]), estado_civil: pick(["Solteiro(a)", "Casado(a)", "Divorciado(a)"]),
    vencimento_salario: String(int(28, 95) * 100),
  });
  if (i % 3 === 0) {
    const ano = thisYear - 1;
    await api("POST", `/funcionarios/${id}/ferias`, {
      periodo_aquisicao: `${ano}-${ano + 1}`, periodo_utilizacao: `jan/${ano + 1}`,
      data_inicio: date(thisYear, int(1, 11), 1), data_fim: date(thisYear, int(1, 11), 30),
    }).catch(() => {});
  }
  if (i % 5 === 0) {
    await api("POST", `/funcionarios/${id}/beneficiarios`, {
      nome: person(), parentesco: pick(["Filho(a)", "Cônjuge"]), data_nascimento: date(int(2005, 2022), int(1, 12), int(1, 28)),
    }).catch(() => {});
  }
  funcionarios++;
}

const cursos = ["Administração", "Direito", "Ciência da Computação", "Jornalismo", "Ciências Contábeis", "Serviço Social"];
let estagiarios = 0;
for (let i = 0; i < 14; i++) {
  const setor = setores[(i * 3) % setores.length];
  await api("POST", "/estagiarios", {
    nome: person(), curso: pick(cursos), setor_id: setor.id, status: "ativo",
    ra: String(20230000 + i * 113), cpf: makeCpf(),
    nome_emergencia: person(), contato_emergencia: phone(),
    banco: pick(["Banco do Brasil", "Caixa", "Bradesco"]), agencia: String(int(1000, 9999)), conta_corrente: `${int(10000, 99999)}-${int(0, 9)}`,
    valor_bolsa: "1200.00", data_inicio_estagio: date(thisYear, int(1, 6), 1), data_fim_estagio: date(thisYear + 1, int(1, 6), 1),
    horario: "08:00 às 14:00", horario_entrada: "08:00", horario_saida: "14:00",
  });
  estagiarios++;
}

console.log(`✅ Demonstração aplicada: ${setores.length} setores, ${funcionarios} funcionários e ${estagiarios} estagiários.`);
