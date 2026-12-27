# Politique de sécurité

<!-- languages -->

[English](../../.github/SECURITY.md) · [中文](../zh/security-policy.md) · [Español](../es/security-policy.md) · [Português (Brasil)](../pt-BR/security-policy.md) · [日本語](../ja/security-policy.md) · **Français** · [Русский](../ru/security-policy.md) · [Deutsch](../de/security-policy.md) · [한국어](../ko/security-policy.md) · [Bahasa Indonesia](../id/security-policy.md) · [Türkçe](../tr/security-policy.md) · [Tiếng Việt](../vi/security-policy.md)

<!-- /languages -->

Un problème de sécurité est une erreur dans url.vet que quelqu'un pourrait exploiter pour nuire : lire des informations privées, par exemple, ou prendre le contrôle d'un serveur. Si vous en trouvez un, merci de nous le dire.

## Signaler une vulnérabilité

**Prévenez-nous en privé. N'ouvrez pas d'issue ni de pull request publique**, car d'autres pourraient exploiter le problème avant qu'il soit corrigé.

- **La meilleure façon :** [signalez-le sur GitHub](https://github.com/urlvet/urlvet/security/advisories/new). Seules les personnes qui maintiennent url.vet peuvent le voir.
- **Ou envoyez un e-mail** à [hi@url.vet](mailto:hi@url.vet) avec « Security » dans l'objet. Si vous n'avez pas de nouvelles sous 3 jours, vérifiez votre dossier de courrier indésirable, puis écrivez de nouveau ou passez par GitHub.

Dites-nous :

- quel est le problème, et ce que quelqu'un pourrait en faire
- comment le provoquer, étape par étape, avec un exemple si vous en avez un
- quelle version vous avez testée, et comment elle tournait (avec Docker, derrière Cloudflare, etc.)

## Ce qui se passe ensuite

1. **Sous 3 jours,** nous répondons pour confirmer la réception.
2. Nous l'essayons nous-mêmes et vous disons ce que nous constatons.
3. Nous le corrigeons et vous tenons au courant. Nous visons à publier la correction dans les 30 jours suivant la confirmation du problème.
4. Nous publions un [avis de sécurité](https://github.com/urlvet/urlvet/security/advisories), une annonce publique qui explique le problème, et nous demandons un numéro officiel (CVE) s'il est assez grave. Nous vous remercions en citant votre nom, sauf si vous préférez le contraire.

Merci de garder les détails pour vous jusqu'à la publication de l'avis. Ensuite, vous pouvez tout à fait écrire à ce sujet.

## Ce qui est concerné

**Oui :** le backend, le site web, l'extension Chrome et les fichiers Docker de ce dépôt.

**Non :**

- Les paramètres que le site web affiche volontairement, comme les valeurs `PUBLIC_*` dans `/_app/env.js`
- Les problèmes qui n'arrivent que lorsque url.vet est mal installé, sauf si notre propre documentation vous a dit de faire ainsi
- L'envoi massif de trafic vers le site
- Les rapports d'outils d'analyse automatique, sans exemple qui fonctionne réellement

## Si vous faites tourner votre propre copie

- Gardez-la [à jour](deployment.md#6-mises-à-jour). Utilisez la dernière version de la branche `main`.
- Placez devant elle un proxy comme Caddy, et n'ouvrez pas les ports `8080`, `3000`, `6379` ou `9222` à Internet. Le [Déploiement](deployment.md) montre comment faire.
- Si Cloudflare ou un autre service se connecte directement au backend, il vous faut [un paramètre de plus](configuration.md#ip-du-client-et-limite-de-requêtes).
- Si vous utilisez `TRUSTED_PLATFORM`, assurez-vous que seule cette plateforme peut atteindre le backend, par exemple avec un pare-feu qui n'autorise que ses plages d'adresses IP.

<!-- translated from .github/SECURITY.md 9b18a62bbfa2 -->
