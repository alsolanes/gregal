---
name: gregal-permisos
description: permis|permisos|aprovacions|git push|gh release|release|allow rule|regla allow|regles allow|fewer approvals|auto-review
---
Les accions de risc (fer `git push`, pujar o editar una release amb `gh release`, tocar serveis, esborrar fora del projecte) demanen confirmació fins i tot amb autonomia total. Si són part del teu flux habitual, pots donar-los **consentiment previ** amb una regla `allow` explícita a `permissions.rules` del config (`~/.config/gregal/config.yaml`). Per exemple, per publicar releases locals sense aturades:

```yaml
permissions:
  rules:
    bash:
      "git push origin main": allow
      "git push origin v*": allow
      "git tag *": allow
      "gh release upload *": allow
      "gh release edit *": allow
```

Les regles de `bash` miren l'ordre etapa per etapa (`&&`, `||`, `;`, `|`): cada etapa ha de tenir el seu `allow`. Només les regles explícites de `permissions.rules` (o els patrons dins de `permissions.tools`) fan aquest consentiment previ; un `allow` general a `permissions.tools` no salta el filtre de risc. Comprova el config amb `gregal --check-config` i reinicia o recarrega la interfície perquè el llegeixi.

Aquest consentiment previ no salta mai les proteccions fortes: els secrets (claus SSH, keystores, `config.yaml`), esborrar el projecte sencer, les ordres que el classificador denega (`sudo`, `rm -rf /`, `curl | sh`) i les escriptures fora del projecte o amb redirecció. El mode `auto-review` és una altra via per reduir preguntes en mode Actua, però en mode autònom no hi intervé i no pot aprovar aquestes accions de risc.
