# Stripe-Hub-Anbindung

Plugin mit einem Skill, der eigene Apps an den Abrechnungsdienst `stripe-hub` anbindet (privates Repo `LeonNonnast/stripe-hub`): Abo-Plan und Coupons in Stripe, Checkout, signierter Callback und Freischaltung in der App, Registrierung und Go-Live im Hub.

- Skill: [skills/stripe-hub-integration/SKILL.md](skills/stripe-hub-integration/SKILL.md)
- App-Seite mit Codebeispielen: [references/app-side.md](skills/stripe-hub-integration/references/app-side.md)
- Hub-Seite: [references/hub-registration.md](skills/stripe-hub-integration/references/hub-registration.md)

Der verbindliche Contract steht im README von `stripe-hub`; der Skill verweist darauf, statt ihn zu kopieren. Ohne Zugang zu diesem Repo nützt das Plugin nur als Vorlage.

Installation wie beim Leno Guide über den Marketplace ([README im Stamm](../README.md)), in Claude Code auch einzeln:

```
/plugin install stripe-hub-integration --marketplace LeonNonnast/leno_plugin
```
