const fs = require('fs');
const path = require('path');

const SKILLS_DIR = path.join(__dirname, '..', 'skills');
const MANIFEST_PATH = path.join(__dirname, '..', 'manifest.json');

function generateManifest() {
  console.log("🛠️ Compiling manifest index file...");
  const manifest = {
    name: "botchain-skills",
    description: "Canonical AI Agent Skills registry for BOT Chain L1 development",
    updatedAt: new Date().toISOString(),
    skills: []
  };

  if (!fs.existsSync(SKILLS_DIR)) {
    console.error("❌ Error: skills directory not found.");
    process.exit(1);
  }

  const subdirs = fs.readdirSync(SKILLS_DIR);

  subdirs.forEach(dir => {
    const dirPath = path.join(SKILLS_DIR, dir);
    if (fs.statSync(dirPath).isDirectory()) {
      const skillFile = path.join(dirPath, 'SKILL.md');
      if (fs.existsSync(skillFile)) {
        manifest.skills.push({
          slug: dir,
          path: `skills/${dir}/SKILL.md`,
          metadataPath: `skills/${dir}/package.json`
        });
      }
    }
  });

  fs.writeFileSync(MANIFEST_PATH, JSON.stringify(manifest, null, 2), 'utf8');
  console.log(`🎉 Generated manifest.json at ${MANIFEST_PATH}`);
}

generateManifest();
