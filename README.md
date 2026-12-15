# ARA 521 — Saúde Pessoal

![Demonstração do ARA 521](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 521">

**Seu prontuário de papel, só que local: exames, hábitos e consultas organizados na sua máquina — sem nuvem e sem fingir que é médico.**

> ⚠️ **Ressalva importante:** o ARA 521 é uma ferramenta de **organização pessoal**. Ele **não substitui médico**, não diagnostica, não prescreve e não interpreta exame por você. Ele apenas compara cada valor com a faixa de referência que você informou no arquivo e faz contas de organização (adesão a hábitos, dias até a consulta, IMC). Exame fora da faixa é assunto para o profissional que acompanha você.

Família ARA 5xx (Agentes de Domínio). Local e privado: roda em `127.0.0.1:5210`, só com a biblioteca padrão do Go, sem dependências, sem CDN e sem mandar dado algum para fora da máquina. Não há integração com laboratório, convênio ou IA — os dados são os que você digita ou coloca no arquivo JSON.

## O que faz

- **Exames** — cada exame traz valor, unidade e a faixa de referência (mín–máx) informada por você; o agente classifica como `abaixo`, `dentro` ou `acima` da faixa e mostra o desvio na unidade do exame.
- **Hábitos** — registros dia a dia (fez/não fez) viram adesão percentual, sequência atual e média da semana.
- **Consultas** — a partir de uma data de referência, encontra a próxima consulta e quantos dias faltam.
- **IMC** — peso ÷ altura² com a faixa estatística populacional (referência, não diagnóstico individual).
- **Interface web** em forma de prontuário de papel pautado, com abas laterais (Exames/Hábitos/Consultas), furos de fichário e carimbo — funcional, com calculadora de IMC chamando a API local.
- **Gráfico SVG** gerado pelo próprio código (comando `grafico`), determinístico byte a byte.

## Exemplo conferido (demo)

`./bin/ara521 demo` usa dados fictícios fixos (referência 2026-12-15) e imprime, entre outras linhas:

```text
IMC: 24.5 (faixa 18,5 a 24,9) — referência populacional, não diagnóstico
  Glicemia em jejum    98.0 mg/dL  faixa 70–99 → dentro
  Colesterol LDL      145.0 mg/dL  faixa 0–130 → acima (desvio de 15.0 mg/dL)
  Vitamina D           18.0 ng/mL  faixa 30–100 → abaixo (desvio de 12.0 ng/mL)
Fora da faixa informada: 2 de 4
Adesão média: 76.2%
Próxima consulta: Clínico geral em 2026-12-20 (UBS do bairro), daqui a 5 dias
```

![Prontuário do ARA 521](assets/print.png)

![Gráfico gerado pelo próprio ARA 521](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara521 demo                              # demonstração determinística offline
./bin/ara521 analisar exemplo/prontuario.json  # resume seu prontuário JSON
./bin/ara521 analisar meu.json 2026-12-15      # com data de referência
./bin/ara521 imc 72.5 1.72                     # IMC 24.5 · faixa 18,5 a 24,9
./bin/ara521 grafico assets/grafico.svg        # regenera o gráfico
./bin/ara521 serve                             # http://127.0.0.1:5210
./bin/ara521 --version
```

O formato do arquivo está em [`exemplo/prontuario.json`](exemplo/prontuario.json): `paciente`, `pesoKg`, `alturaM`, `exames[]` (`nome`, `valor`, `unidade`, `min`, `max`, `data`), `consultas[]` (`especialidade`, `data`, `local`) e `habitos[]` (`nome`, `meta`, `registros` de booleanos, um por dia). A faixa de cada exame é a que veio no seu laudo — o agente não inventa referência.

## Interface web e API JSON

`./bin/ara521 serve` sobe só em localhost (`127.0.0.1:5210`):

| Rota | O que devolve |
|---|---|
| `GET /` | prontuário de papel com abas e carimbo |
| `GET /api/health` | `{"ok":true,"agente":"ara521","porta":5210}` |
| `GET /api/demo` | resumo JSON da demo (IMC, exames, hábitos, próxima consulta) |
| `POST /api/analisar` | `{"prontuario": {...}, "referencia": "2026-12-15"}` → resumo |
| `POST /api/imc` | `{"pesoKg":72.5,"alturaM":1.72}` → `{"imc":24.5,"faixa":"18,5 a 24,9",...}` |

## Testes

```bash
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico com diff byte a byte + demo
make assets  # regenera print.png e demo.gif (Python + PIL)
```

Os testes cobrem IMC e faixas, classificação de exames (abaixo/dentro/acima com desvio), adesão e sequência de hábitos, próxima consulta, demo e gráfico determinísticos e o servidor (`/api/health`, `/api/demo`, `/api/imc`, página). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda testes, demo, gráfico com diff e os comandos `analisar`/`imc`.

## Privacidade

Tudo local: nenhum dado de saúde sai da máquina, não há conta, telemetria nem rede externa. O servidor escuta apenas em `127.0.0.1`. Seus arquivos JSON ficam onde você os guardar — proteja-os como protegeria um prontuário de papel.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
