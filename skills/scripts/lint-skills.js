const fs = require('fs');
const path = require('path');

const SKILLS_DIR = path.join(__dirname, '..', 'skills');

function validateSkills() {
  console.log("🔍 Starting validation checks for botchain-skills...");
  let errors = 0;

  if (!fs.existsSync(SKILLS_DIR)) {
    console.error("❌ Error: skills directory not found.");
    process.exit(1);
  }

  const subdirs = fs.readdirSync(SKILLS_DIR);

  subdirs.forEach(dir => {
    const dirPath = path.join(SKILLS_DIR, dir);
    if (fs.statSync(dirPath).isDirectory()) {
      const skillFile = path.join(dirPath, 'SKILL.md');
      if (!fs.existsSync(skillFile)) {
        console.error(`❌ Missing SKILL.md in: ${dir}`);
        errors++;
      } else {
        const content = fs.readFileSync(skillFile, 'utf8');
        if (!content.includes('#') || content.trim().length === 0) {
          console.error(`❌ Empty or malformed SKILL.md in: ${dir}`);
          errors++;
        } else {
          console.log(`✅ Validated skill: ${dir}`);
        }
      }
    }
  });

  if (errors > 0) {
    console.error(`❌ Lint finished with ${errors} error(s).`);
    process.exit(1);
  } else {
    console.log("🎉 All skills validated successfully!");
  }
}

validateSkills();
