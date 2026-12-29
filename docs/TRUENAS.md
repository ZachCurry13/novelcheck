# Installing NovelCheck on TrueNAS SCALE (step by step)

This guide is for TrueNAS SCALE **24.10 (Electric Eel) or newer**. It takes about 10 minutes and happens entirely in web pages. You don't need a terminal or any command line.

You'll need:
- Your TrueNAS web address (for example `http://192.168.1.50`).
- To know roughly where your **Calibre library** is (for example somewhere inside your `media` share). You'll pick the exact folder later, inside NovelCheck.

---

## Step 1: Make a folder for NovelCheck's own data

NovelCheck keeps its settings, users, and book ratings in one small file. It needs a home, ideally on your fast (SSD) pool.

1. In TrueNAS, open **Datasets** from the left menu.
2. Click the pool you want to use (your SSD pool if you have one), then **Add Dataset**.
3. Enter:
   - **Name:** `novelcheck`
   - **Dataset Preset:** `Apps`. This lets apps save files there.
4. Click **Save**.
5. Write down the path shown at the top of the dataset's details, for example `/mnt/ssd/novelcheck`. You'll need it in Step 3.

## Step 2: Note the folder that contains your books

You don't need the exact Calibre folder. A **parent** folder is fine, for example your whole `media` share at `/mnt/tank/media`. In Step 5 you'll click through it inside NovelCheck to the exact library (for example `books/Calibre Library`), or let NovelCheck find it for you.

1. In **Datasets**, find the dataset that holds your books and write down its path, for example `/mnt/tank/media`.
2. **Permissions:** NovelCheck only *reads* this folder, it never changes your books. If Plex or Calibre already run as TrueNAS apps, it's usually readable already. If NovelCheck later can't see it, see [Troubleshooting](#troubleshooting).

## Step 3: Install the app

TrueNAS has two ways to install an app that isn't in its catalog. They give the same result, so pick whichever you prefer:
- **Option A: Install Custom App**, a fill-in-the-boxes form.
- **Option B: Install via YAML**, pasting one block of text.

Both use the NovelCheck image `ghcr.io/zachcurry13/novelcheck` and keep TrueNAS's default pull policy, **only pull the image if it isn't on the NAS yet**. NovelCheck then starts from its own copy, even at boot before the internet is up. New versions arrive through TrueNAS's **Update** button (see [Updating NovelCheck](#updating-novelcheck)).

### Option A: Install Custom App (form)

1. Open **Apps** from the left menu, click **Discover Apps** (top right), then **Custom App**.
2. Fill in these sections. Leave anything not listed here at its default.

| Section | Field | Enter |
|---|---|---|
| Application Name | Application Name | `novelcheck` |
| Image Configuration | Repository | `ghcr.io/zachcurry13/novelcheck` |
| | Tag | `latest` |
| | Pull Policy | **Only pull image if not present on host** (the default) |
| Container Configuration | Timezone | your time zone, for example `America/New_York` |
| | Restart Policy | **Unless Stopped** |
| Security Context Configuration | Custom User | tick it, then **User ID** `568` and **Group ID** `568` |
| Network Configuration | Ports → **Add** | Container Port `8080`, Host Port `30080`, Protocol **TCP** |
| Storage Configuration | Storage → **Add** (1st) | Type **Host Path**, Mount Path `/data`, Host Path = your **Step 1** folder (for example `/mnt/ssd/novelcheck`) |
| | Storage → **Add** (2nd) | Type **Host Path**, Mount Path `/calibre`, Host Path = your **Step 2** folder (for example `/mnt/tank/media`), and tick **Read Only** |

3. Click **Install**. TrueNAS downloads NovelCheck, which takes a minute or two. Wait until the app shows **Running**.

Field names can differ slightly between TrueNAS versions (for example "Ports" may be "Port Forwarding"). Look for the closest match.

### Option B: Install via YAML

1. Open **Apps** from the left menu, then click **Discover Apps** (top right).
2. Click the **⋮** (three dots) menu at the top right and choose **Install via YAML**.
3. **Name:** `novelcheck`
4. Paste the text below into the big box, then change the **three lines marked `👈 CHANGE`**:

```yaml
services:
  novelcheck:
    image: ghcr.io/zachcurry13/novelcheck:latest
    pull_policy: missing
    container_name: novelcheck
    restart: unless-stopped
    user: "568:568"
    ports:
      - "30080:8080"
    environment:
      TZ: America/New_York                   # 👈 CHANGE to your time zone
    volumes:
      - /mnt/ssd/novelcheck:/data            # 👈 CHANGE left side to your Step 1 path
      - /mnt/tank/media:/calibre:ro          # 👈 CHANGE left side to your Step 2 path
```

   - On the two volume lines, only change the part **before** the `:`. Leave `:/data` and `:/calibre:ro` exactly as they are.
5. Click **Save**. TrueNAS downloads NovelCheck, which takes a minute or two. Wait until the app shows **Running**.

## Step 4: Create your admin account

1. In your browser, go to `http://YOUR-TRUENAS-IP:30080`, for example `http://192.168.1.50:30080`.
2. The first time, NovelCheck shows **Welcome to NovelCheck**. Choose your admin username and password, then click **Create admin account**.
   - Do this right after installing. Until an admin account exists, anyone on your network who opens the page could create it.
3. A short **How to** guide opens. Click through it, or skip it. You can reopen it any time from **❔ Help** at the top or **How to use NovelCheck** at the bottom.

## Step 5: First-time setup (inside NovelCheck)

Open the **Admin** tab.

1. **Pick your Calibre library:** under **E-readers & Delivery**, in the **Calibre Library** box, click **Find libraries automatically** and then **Use this** next to your library. Or click **Browse folders…**, click through to it (for example `books` → `Clean Library`), and click **Use this**. Folders that are Calibre libraries show a 📚 **Calibre library** badge. NovelCheck then loads your books, which takes a few seconds.
2. **AI settings** (the AI that rates books), under **AI & Scans**, in the **Your AI** card:
   - Pick your **AI provider**: OpenAI, Anthropic Claude, Google Gemini, Perplexity, or Ollama (a free AI running on your own server). NovelCheck fills in the right address, a small low-cost model, and prices.
   - Paste the provider's **API key**. Click **Show setup steps** under the menu for step-by-step instructions for that provider, or see [AI_PROVIDERS.md](AI_PROVIDERS.md). Not sure which to choose? Click **Which one should I pick?**. Ollama doesn't need a key.
   - Click **Save settings**.
3. Under **AI & Scans → When it runs**, set **Books per “Rate waiting books now”** to something small like `5`, then click **Rate waiting books now**. Watch "Tokens this hour" and "Spent to date" to see real costs before running bigger batches. With a local AI such as Ollama, NovelCheck also rates waiting books by itself while it's idle (**AI & Scans → Automatic rating**).
4. **Accounts:** under **People & Rules**, add everyone else:
   - **Editor**: for a spouse or co-parent. They can check and correct ratings, run scans, import Kindles, and manage kids' accounts, but can't change AI or email settings, API keys, or backups.
   - **Restricted (Kid)**: starts with the strictest content rules on. Untick any you don't need.
5. **Send-to-Kindle (optional):** under **E-readers & Delivery**, fill in the SMTP box. With Gmail, use host `smtp.gmail.com`, port `587`, your Gmail address, and a Gmail *App Password*. Click **Send test email**. Then add that Gmail address to Amazon's **Approved Personal Document E-mail List**.

## Step 6: Put it on your phone's home screen

- **iPhone (Safari):** open the NovelCheck address, tap **Share**, then **Add to Home Screen**.
- **Android (Chrome):** open the address and tap **Install app** (or ⋮ → **Add to Home screen**).

To use NovelCheck away from home (on cellular, or at a friend's house), turn on the built-in Cloudflare Tunnel under **Admin → E-readers & Delivery → Remote access**. Click **Show setup steps** there, or see [REMOTE_ACCESS.md](REMOTE_ACCESS.md). It needs a free Cloudflare account and a domain name, and no router changes.

---

## Updating NovelCheck

When a new version comes out, admins and editors see a green **"NovelCheck x.y.z is available"** banner in the app, and **What's new** (bottom of every page) shows the release notes.

To update, go to **Apps** and click **novelcheck**. When TrueNAS shows that an update is available, click **Update**. Your books, ratings, and users are kept. (TrueNAS checks for new images now and then, so it may take a while to notice a new version. The update notice for custom apps needs TrueNAS 24.10.1 or newer.)

If TrueNAS doesn't offer the update, download it yourself, then restart the app on it:
1. **Apps → Configuration → Manage Container Images → Pull Image** (the menu names can differ slightly between TrueNAS versions). Enter `ghcr.io/zachcurry13/novelcheck` with the tag `latest`, and pull it.
2. Click **novelcheck → Edit**, then **Save** without changing anything. The app restarts on the new version.

Or, from **System → Shell**: `sudo docker pull ghcr.io/zachcurry13/novelcheck:latest`, then step 2.

The version you are running shows at the bottom of every page (and at the top right on a computer). Admins can turn the update check off under **Admin → Server → Switches → Sign-in & Updates**.

**Installed before version 1.26.1 with the pull policy "Always"?** That still works, but then TrueNAS must download NovelCheck on every start, including at boot, and the app may fail to start when the internet or GitHub is slow (for example "Timed out waiting for response"). To switch, **Edit** the app and set **Pull Policy** to **Only pull image if not present on host** (form), or change `pull_policy: always` to `pull_policy: missing` (YAML), then **Save**.

## Backups

NovelCheck copies its database every day by itself (see [Backing up and restoring](BACKUP.md)). To keep a copy somewhere else: **Admin → Server → Switches → Download a backup**, a zip with `novelcheck.db` in it. Keep that file somewhere safe. It contains passwords (scrambled) and your API keys.

## Troubleshooting

| Problem | Fix |
|---|---|
| App won't start, logs say **permission denied** on `/data` | The Step 1 dataset must use the **Apps** preset. Or: **Datasets → novelcheck → Permissions → Edit** and give the **apps** user (568) *Modify* access. |
| **Browse folders…** shows nothing, or says **permission denied** | Give the **apps** user *Read* access to the Step 2 dataset: **Datasets → that dataset → Permissions → Edit → Add Item → User: apps → Read**, and tick **Apply permissions recursively**. |
| **Find libraries automatically** finds nothing | Check the Step 3 path points at the folder that *contains* your library somewhere inside it. The search goes up to 5 folders deep; use **Browse folders…** for anything deeper. |
| Can't open `http://…:30080` | Another app may already use port 30080. Edit the app and change `30080` to another number like `30081`. |
| Forgot a password | Another admin can reset it under **Admin → People & Rules → Reset password**. Editors can reset kids' passwords the same way under **Manage**. |
| Locked out of the only admin account | Open **Apps → novelcheck → Shell** (the icon on the container row, next to Logs) and type `novelcheck reset-password YOUR-USERNAME`. It prints a new password; sign in with it and change it under **Profile**. (`novelcheck users` lists the account names.) |
| Asked to sign in every time | Make sure **Keep me signed in on this device** is ticked when you sign in. You then stay signed in as long as you use NovelCheck at least once every 30 days (admins can change this under **Admin → Server → Switches → Sign-in & Updates**). Some things always need a separate sign-in: the iPhone home-screen app and Safari keep separate logins, each address you use (for example your TrueNAS IP and a Cloudflare address) needs its own sign-in, and private browsing windows forget you when closed. |
| Updated but the version number didn't change | TrueNAS restarted the copy it already had. Pull the new image and **Edit → Save** the app, as described in [Updating NovelCheck](#updating-novelcheck). |
| The app doesn't start after a reboot, or TrueNAS says **Timed out waiting for response** | TrueNAS is trying to download NovelCheck at boot. Set the pull policy to **Only pull image if not present on host** as described at the end of [Updating NovelCheck](#updating-novelcheck). |
| See what's going on | **Apps → novelcheck → Logs** (the icon on the container row). |
| NovelCheck keeps stopping, or something in the background goes wrong | NovelCheck starts in **safe mode** by itself after 3 unexpected stops within a few minutes: the app works, but Calibre sync, rating and Deep Scans are paused, and admins see a banner with **Leave safe mode**. You can also turn it on from the app's **Shell** with `novelcheck safe-mode on` (then restart the app). `novelcheck check` looks for database damage and says what's set up. |
| Want a backup from the command line | In the app's **Shell**: `novelcheck backup`. It saves a copy in the `backups` folder of your Step 1 dataset. |
