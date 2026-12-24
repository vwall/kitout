(() => {
  'use strict';

  const $ = selector => document.querySelector(selector);
  const all = selector => [...document.querySelectorAll(selector)];
  const make = (tag, text, className = '') => {
    const element = document.createElement(tag);
    element.textContent = text;
    element.className = className;
    return element;
  };
  function select(buttons, active) {
    buttons.forEach((button, index) => button.setAttribute('aria-pressed', String(active(button, index))));
  }
  function label(button, name, icon) {
    button.querySelector('span').textContent = name;
    button.querySelector('use').setAttribute('href', '#' + icon);
  }

  // Each bit selects one group in the corresponding set of recorded runs.
  const demos = {
    workstation: {
      groups: [
        ['Packages and apps', 'Git, gh, asdf, pnpm, Ghostty, and Rectangle'],
        ['Node.js runtime', 'Pin Node.js 24.18.0 in ~/.tool-versions with asdf.'],
        ['Project workspace', 'Create ~/code and clone Kitout into it.'],
        ['Dotfile group', 'Link gitconfig and zshrc as hidden files.'],
        ['Disk encryption check', 'Verify that FileVault is enabled.']
      ],
      intro: 'Preview the changes needed for this setup.',
      hint: 'Git, asdf, and Rectangle are installed. FileVault is on. The demo includes gitconfig and zshrc under ./home.'
    },
    dotfiles: {
      groups: [
        ['Working directories', 'Create ~/code and keep the existing ~/.config directory.'],
        ['Git settings', 'Link ~/.gitconfig to ./dotfiles/gitconfig.']
      ],
      intro: 'Kitout skips directories that already exist and links files back to their source.',
      hint: 'The demo includes ./dotfiles/gitconfig beside the YAML file. Existing files in ~/.config stay in place.'
    },
    skills: {
      groups: [
        ['Nuxt practices', 'Copy a local skill for Vue and Nuxt development.'],
        ['Rails practices', 'Copy a local skill for Rails development.']
      ],
      intro: 'Copy each skill folder into ~/.codex/skills without replacing existing files.',
      hint: 'Each source folder includes a SKILL.md. Kitout copies each folder into ~/.codex/skills.'
    },
    upgrades: {
      groups: [
        ['GitHub CLI', 'Target the gh formula with brew:gh.'],
        ['Ghostty', 'Target the terminal app with cask:ghostty.']
      ],
      hint: 'Choose upgrade targets. The filter changes the command and leaves your YAML intact.'
    }
  };
  const standardSteps = ['Status', 'Dry run', 'Apply', 'Run again'];
  const upgradeSteps = ['Check', 'Preview', 'Upgrade', 'Recheck'];
  const defaults = id => id === 'upgrades' ? 1 : (1 << demos[id].groups.length) - 1;
  const masks = Object.fromEntries(Object.keys(demos).map(id => [id, defaults(id)]));
  const steps = all('[data-step]');
  const run = $('#run');
  const screen = $('.screen');
  let current = 'workstation';
  let step = 1;
  let fullLog = false;
  let playing = false;
  let timer;
  let paused = false;
  const recording = () => kitoutRecordings[current][masks[current]];

  function renderYaml() {
    const lines = recording().yaml.split('\n');
    const code = $('#yaml');
    code.replaceChildren();
    lines.forEach((text, index) => {
      const line = make('span', '', 'line');
      const match = text.match(/^(\s*(?:- )?)(\w+):(.*)$/);
      if (match) {
        const [, space, key, rest] = match;
        line.append(space, make('span', key, space ? 'key' : 'group'), ':');
        const literal = /^\s*(true|false|1)$/.test(rest);
        rest.split(/([[,\]{}])/).forEach(part => {
          if (part) line.append(make('span', part, literal ? 'literal' : /[[,\]{}]/.test(part) ? '' : 'value'));
        });
      } else {
        line.textContent = text;
      }
      if (index) code.append('\n');
      code.append(line);
    });
    $('.source').scrollTop = $('.source').scrollLeft = 0;
    $('#length').textContent = lines.length + ' lines';
  }

  function renderOptions() {
    $('#choices').replaceChildren();
    $('#options legend').textContent = current === 'upgrades' ? 'Upgrade targets' : 'Include in this setup';
    $('#hint').textContent = demos[current].hint;
    demos[current].groups.forEach(([title, note], index) => {
      const option = document.createElement('label');
      const input = document.createElement('input');
      const bit = 1 << index;
      input.type = 'checkbox';
      input.checked = Boolean(masks[current] & bit);
      const words = document.createElement('span');
      words.append(make('b', title), make('small', note));
      option.append(input, words);
      $('#choices').append(option);
      input.addEventListener('change', () => {
        const next = masks[current] ^ bit;
        if (!next) {
          input.checked = true;
          notify('Keep at least one option selected.');
          return;
        }
        stop();
        masks[current] = next;
        fullLog = false;
        renderYaml();
        renderStep(1);
      });
    });
  }

  function customize(open) {
    $('#options').hidden = !open;
    $('.source').hidden = open;
    for (const button of all('[aria-controls="options"]')) {
      button.setAttribute('aria-expanded', String(open));
      label(button, open ? 'View YAML' : 'Customize', open ? 'file' : 'tune');
    }
    if (open) $('#options').scrollTop = 0;
  }

  // Format a short view from the same transcript offered by Full log.
  function results(log) {
    const rows = [];
    for (const line of log.split('\n')) {
      const plan = line.match(/^dry-run Would (.+) (\S+)$/);
      const result = line.match(/^[✓!] (\w+)\s+(\w+): (\S+)\s+/);
      if (plan) {
        const verb = plan[1][0].toUpperCase() + plan[1].slice(1);
        const row = make('li', '', 'plan');
        row.append(make('b', '+'), make('span', verb + ' '), make('span', plan[2], 'target'));
        rows.push(row);
      } else if (result) {
        const [, state, type, target] = result;
        const kind = state === 'missing' ? 'missing' : state === 'done' ? 'done' : 'same';
        const row = make('li', '', kind);
        row.append(make('b', kind === 'missing' ? '!' : '✓'), make('span', type + ': ' + target), make('span', state, 'state'));
        rows.push(row);
      }
    }
    return rows;
  }

  function describe(count) {
    if (current === 'upgrades') {
      return [
        'Two managed packages have updates available.',
        'Only the selected targets will be upgraded. Customize the selection to change the command.',
        'Kitout upgrades the selected targets and leaves everything else alone.',
        count ? 'The other update is still available. A targeted upgrade leaves it alone.' : 'Both targets are up to date.'
      ][step];
    }
    return [
      'Compare the current setup with kitout.yaml.',
      count ? demos[current].intro : 'Everything in this file is already in place.',
      'Kitout rechecks each resource and skips everything that already matches.',
      'Run the same command again. Everything matches, so Kitout makes no changes.'
    ][step];
  }

  function renderStep(index, animate = false) {
    step = index;
    select(steps, (_, i) => i === step);
    const log = recording().logs[step];
    const rows = results(log);
    const summary = log.match(/^Summary: (.*)$/m)?.[1];
    const noun = current === 'upgrades' ? 'upgrade' : 'change';
    const plan = rows.length + ' ' + noun + (rows.length === 1 ? '' : 's') + ' planned';
    $('#summary').textContent = summary || plan + ' · Dry run';
    $('#plan-size').textContent = step === 1 ? plan : $('#length').textContent;
    $('#raw').textContent = log;
    $('#raw').hidden = !fullLog;
    $('#compact').hidden = fullLog;
    $('#toggle-log').setAttribute('aria-pressed', String(fullLog));
    label($('#toggle-log'), fullLog ? 'Summary' : 'Full log', fullLog ? 'stack' : 'log');
    $('#command').textContent = log.split('\n', 1)[0].slice(2);
    $('#caption').textContent = describe(rows.length);
    $('#results').replaceChildren(...rows);
    screen.scrollTop = 0;

    // Playback uses a single cancellable timer. Manual navigation always shows the whole step.
    if (!animate) return;
    const reveal = !fullLog && !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (reveal) rows.forEach(row => { row.hidden = true; });
    let visible = 0;
    function advance() {
      if (reveal && visible < rows.length) {
        rows[visible++].hidden = false;
        screen.scrollTop = screen.scrollHeight;
        timer = setTimeout(advance, 120);
      } else {
        timer = setTimeout(() => {
          if (step === steps.length - 1) stop('complete');
          else renderStep(step + 1, true);
        }, fullLog ? 5500 : 3400);
      }
    }
    advance();
  }

  function stop(reason) {
    clearTimeout(timer);
    playing = false;
    paused = reason === 'pause';
    if (paused) {
      all('#results li').forEach(row => { row.hidden = false; });
      label(run, 'Resume', 'play');
    } else if (reason === 'complete') label(run, 'Replay', 'again');
    else label(run, 'Run demo', 'play');
  }

  function showPane(pane, optionsOpen = false) {
    customize(optionsOpen);
    $('.console').dataset.mobile = pane;
    const output = pane === 'output';
    label($('#switch'), output ? 'YAML' : 'Plan', output ? 'file' : 'terminal');
  }

  function chooseDemo(id) {
    stop();
    current = id;
    fullLog = false;
    select(all('[data-demo]'), button => button.dataset.demo === id);
    const titles = id === 'upgrades' ? upgradeSteps : standardSteps;
    steps.forEach((button, index) => { button.textContent = titles[index]; });
    showPane('output');
    renderYaml();
    renderOptions();
    renderStep(1);
  }

  all('[data-demo]').forEach(button => button.addEventListener('click', () => chooseDemo(button.dataset.demo)));
  steps.forEach((button, index) => button.addEventListener('click', () => {
    stop();
    renderStep(index);
  }));
  $('#switch').addEventListener('click', () => {
    if (playing) stop('pause');
    showPane($('.console').dataset.mobile === 'output' ? 'yaml' : 'output');
  });
  $('#customize').addEventListener('click', () => {
    if (playing) stop('pause');
    customize($('#options').hidden);
  });
  $('#mobile-customize').addEventListener('click', () => {
    if (playing) stop('pause');
    showPane('yaml', $('#options').hidden);
  });
  $('#toggle-log').addEventListener('click', () => {
    if (playing) stop('pause');
    fullLog = !fullLog;
    renderStep(step);
  });
  $('#reset').addEventListener('click', () => {
    masks[current] = defaults(current);
    chooseDemo(current);
  });
  run.addEventListener('click', () => {
    if (playing) return stop('pause');
    showPane('output');
    playing = true;
    label(run, 'Pause', 'pause');
    renderStep(paused ? step : 0, true);
    paused = false;
  });
  document.addEventListener('visibilitychange', () => {
    if (document.hidden && playing) stop('pause');
  });

  function install(method) {
    select(all('[data-method]'), button => button.dataset.method === method);
    $('#brew').hidden = method !== 'brew';
    $('#source').hidden = method !== 'source';
    $('#methods [data-copy]').dataset.copy = method;
  }
  all('[data-method]').forEach(button => button.addEventListener('click', () => install(button.dataset.method)));

  let messageTimer;
  function notify(message) {
    clearTimeout(messageTimer);
    $('.toast').textContent = message;
    messageTimer = setTimeout(() => { $('.toast').textContent = ''; }, 3000);
  }
  all('[data-copy]').forEach(button => button.addEventListener('click', async () => {
    const target = document.getElementById(button.dataset.copy);
    const yaml = target.id === 'yaml';
    try {
      await navigator.clipboard.writeText(target.textContent);
      notify(yaml ? 'Copied kitout.yaml' : 'Copied install commands');
    } catch {
      if (yaml) customize(false);
      const selection = window.getSelection();
      selection.removeAllRanges();
      selection.selectAllChildren(target);
      notify('Text selected. Use your device’s Copy command.');
    }
  }));

  install('brew');
  $('#methods').hidden = false;
  chooseDemo('workstation');
  $('.console').hidden = false;
})();
