// The texts of the UI in Finnish.

import type { Messages } from './en'

const onWeekdays = [
  'sunnuntaisin',
  'maanantaisin',
  'tiistaisin',
  'keskiviikkoisin',
  'torstaisin',
  'perjantaisin',
  'lauantaisin',
]

export const fi: Messages = {
  status: {
    none: '',
    willRecord: 'Tallennetaan',
    recording: 'Tallennus käynnissä',
    conflict: 'Päällekkäisyys',
    skipped: 'Ei tallenneta',
  },

  genres: {
    film: 'Elokuvat ja draama',
    entertainment: 'Viihde',
    news: 'Uutiset',
    factual: 'Asiaohjelmat',
    sports: 'Urheilu',
    kids: 'Lapset',
    culture: 'Kulttuuri',
    none: 'Ei tyyppiä',
  },

  rules: {
    '': '',
    single: 'yksi lähetys',
    daily: 'päivittäin',
    all: 'kaikki lähetykset',
    weekly: 'viikoittain',
    one: 'joku lähetyksistä',
    override: 'poikkeus',
    dontRecord: 'älä tallenna',
    template: 'malli',
    other: 'muu sääntö',
  },

  repeats: {
    none: 'Ei ohiteta',
    subtitle: 'Jakson nimi',
    description: 'Kuvaus',
    subtitleAndDescription: 'Nimi ja kuvaus',
    subtitleThenDescription: 'Nimi tai kuvaus',
  },

  errors: {
    offline: 'Palvelimeen ei saada yhteyttä',
    busy: 'Toinen muutos on kesken',
    unreachable: 'MythTV:hen ei saada yhteyttä',
    timeout: 'MythTV ei vastannut ajoissa',
    backend: 'MythTV palautti virheen',
    backendLogin: 'MythTV hylkäsi kirjautumisen',
    loginRequired: 'Kirjautuminen vaaditaan',
    unknownHost: 'Ohjelmaopasta ei voi käyttää tällä osoitteella',
    crossOrigin: 'Pyyntö tuli toiselta sivustolta',
    writesDisabled: 'Ajastustoiminto ei ole käytössä',
    expressionsDisabled: 'Omia lausekkeita ei sallita',
    invalidRequest: 'Virheellinen pyyntö. Kokeile ladata sivu uudelleen',
    invalidOption: 'Virheellinen tallennusasetus',
    invalidRule: 'Virheellinen sääntö',
    notFound: 'Ei löytynyt',
    programmeEnded: 'Ohjelma on päättynyt',
    hasRule: 'Ohjelmalla on jo tallennussääntö',
    notRecurring: 'Ohjelma ei kuulu tallennettavaan sarjaan',
    notRemovable: 'Tällaista sääntöä voi muuttaa vain MythTV:ssä',
    ruleExists: 'Sääntö on jo olemassa',
    notLoaded: 'Ohjelmatietoja ei ole vielä ladattu',
    internal: 'Palvelimen sisäinen virhe',
  },

  common: {
    back: 'Takaisin ohjelmaoppaaseen',
    close: 'Sulje',
    dismiss: 'Sulje',
    loading: 'Ladataan…',
    now: 'Nyt',
    retry: 'Yritä uudelleen',
    undo: 'Kumoa',
    channel: (id) => `Kanava ${id}`,
    daysLoading: 'Osaa päivistä ladataan vielä.',
    disabled: 'Ajastus ei ole käytössä',
  },

  app: {
    title: 'TV-opas',
    cannotLoad: 'Ohjelmaopasta ei voi ladata',
    loading: 'Ladataan ohjelmaopasta…',
    noDataAfter: (time) => `Ei ohjelmatietoja ${time} jälkeen`,
    noDataBefore: (time) => `Ei ohjelmatietoja ennen ${time}`,
  },

  topBar: {
    replay: 'Toisto',
    replayHint: 'Vanhoja ohjelmatietoja, päivämäärät siirretty alkamaan tästä päivästä',
    search: 'Haku',
    upcoming: 'Tulevat',
    conflicts: (n) => (n === 1 ? 'päällekkäisyys' : 'päällekkäisyyttä'),
    settings: 'Asetukset',
    time: 'Kellonaika',
  },

  freshness: {
    updated: (time) => `Päivitetty ${time}`,
    stale: 'Vanhentunut',
    staleSince: (age) => `Vanhentunut · päivitetty ${age}`,
    justNow: 'juuri äsken',
    minutesAgo: (n) => `${n} min sitten`,
    hoursAgo: (n) => `${n} h sitten`,
  },

  guide: {
    time: 'Aika',
    choose: 'Valitse ohjelma',
    noProgramme: 'Ei ohjelmaa',
    noProgrammes: 'Ei ohjelmia tälle päivälle.',
    unknownChannel: 'Tuntematon kanava',
  },

  upcoming: {
    failed: 'Tulevia tallennuksia ei voitu ladata.',
    empty: 'Ei tulevia tallennuksia.',
    conflicts: 'Päällekkäisyydet',
    recording: 'Tallennus käynnissä',
  },

  search: {
    label: 'Hae nimellä',
    channels: 'Kanavat',
    types: 'Tyypit',
    clear: 'Poista suodattimet',
    record: 'Tallenna kaikki osumat…',
    idle: (letters) => `Kirjoita vähintään ${letters} kirjainta nimestä tai valitse suodatin.`,
    matches: (n) => (n === 1 ? '1 osuma.' : `${n} osumaa.`),
    tooMany: (n, shown) => `${n} osumaa, joista näytetään ${shown} ensimmäistä.`,
    noneYet: 'Ei vielä osumia.',
    none: 'Ei osumia tulevissa ohjelmissa.',
    noneFiltered: 'Ei osumia tulevissa ohjelmissa näillä suodattimilla.',
  },

  settings: {
    title: 'Asetukset',
    language: 'Kieli',
    automatic: 'Automaattinen',
    channels: 'Kanavat',
    note: 'Piilotettuja kanavia ei näytetä ohjelmaoppaassa tällä laitteella.',
    hidden: 'Piilotetut',
    show: 'Näytä',
    allChannels: 'Kaikki kanavat',
    colours: 'Ohjelmien värit',
    coloursNote: 'Ohjelmat, joille kanava ei lähetä tyyppiä, ovat harmaita.',
  },

  details: {
    repeat: 'Uusinta',
    failed: (error) => `Tietoja ei voitu ladata: ${error}`,
    confirmStop: (title, upcoming) => {
      const question = `Lopetetaanko ohjelman ”${title}” kaikkien lähetysten tallennus?`
      if (upcoming === 0) return `${question} Sillä ei ole tulevia tallennuksia.`
      if (upcoming === 1) return `${question} 1 tuleva tallennus peruuntuu.`
      return `${question} ${upcoming} tulevaa tallennusta peruuntuu.`
    },
    expression: 'Säännön lauseke on',
    keep: 'Älä lopeta',
    recordShowing: 'Tallenna tämä lähetys',
    recordSeries: 'Tallenna sarja',
    skip: 'Älä tallenna tätä lähetystä',
    cancelRecording: 'Peru tallennus',
    stopSeries: 'Lopeta sarjan tallennus',
    undoSkip: 'Tallenna sittenkin tämä lähetys',
    removeRule: 'Poista sääntö',
    openInMythTV: 'Avaa sääntö MythTV:ssä',
    showInGuide: 'Näytä oppaassa',
    showChannelDay: 'Näytä kanavan päivä',
    seriesMatch: ({ title, values, channel, weekday, time }) => {
      let text = values.oneShowing ? `yksi ohjelman ”${title}”` : `kaikki ohjelman ”${title}”`
      if (values.thisEpisode) text += ' tämän jakson'
      text += values.oneShowing ? ' lähetys' : ' lähetykset'
      text += values.thisChannel ? ` kanavalla ${channel}` : ' millä tahansa kanavalla'
      if (values.thisWeekday) text += ` ${onWeekdays[weekday]} klo ${time}`
      else if (values.thisTime) text += ` klo ${time}`
      return `Tallennetaan nimen perusteella ${text}.`
    },
  },

  options: {
    more: 'Lisää asetuksia',
    changed: (n) => `${n} muutettu`,
    failed: 'Asetuksia ei voitu ladata. Tallennus käyttää oletuksia.',
    series: 'Sarja',
    any: 'Kaikki tallennukset',
    group: 'Ryhmä',
    thisChannel: (channel) => `Vain kanavalla ${channel}`,
    thisTime: (time) => `Vain klo ${time}, minä päivänä tahansa`,
    thisWeekday: (weekday, time) => `Vain ${onWeekdays[weekday]} klo ${time}`,
    thisEpisode: 'Vain tämä jakso',
    oneShowing: 'Tallenna vain yksi lähetys',
    repeats: 'Uusinnan tunniste (ohita uusinnat)',
    keepAtMost: 'Säilytä enintään',
    keepAll: 'Kaikki',
    keepNote: 'Jos määrä on rajattu, vanhin tallenne poistetaan uuden tieltä.',
    customRule: 'Oma sääntö…',
    startEarly: 'Aloita aikaisemmin',
    endLate: 'Lopeta myöhemmin',
    priority: 'Prioriteetti',
    autoExpire: 'Saa poistaa, kun tallennustila on täynnä',
  },

  rule: {
    title: 'Oma sääntö',
    kind: 'Mitä tallennetaan',
    startsWith: 'Nimen alussa on',
    contains: 'Nimessä on',
    ownExpression: 'Lauseke',
    name: 'Nimi',
    expression: 'Lauseke',
    expressionNote: 'SQL-ehto MythTV:lle, esimerkiksi',
    text: 'Teksti',
    channel: 'Kanava',
    anyChannel: 'Mikä tahansa kanava',
    recordOne: 'Tallenna yksi osuma',
    recordAll: 'Tallenna kaikki osumat',
    noPreview: 'Lausekkeen osumia ei voi näyttää etukäteen. Niiden määrä näytetään tallentamisen jälkeen.',
    tooShort: (letters) => `Kirjoita vähintään ${letters} kirjainta nimestä.`,
    matches: (n) => {
      if (n === 0) return 'Ei vielä osumia tulevissa ohjelmissa.'
      if (n === 1) return 'Noin 1 osuma tulevissa ohjelmissa.'
      return `Noin ${n} osumaa tulevissa ohjelmissa.`
    },
    tooMany: (n, shown) => `Noin ${n} osumaa tulevissa ohjelmissa, joista näytetään ${shown} ensimmäistä.`,
  },

  change: {
    pending: 'Tallennettu. MythTV päivittää vielä ajastuksia.',
    saved: (matches) => {
      if (matches === 0) return 'Tallennettu. Tulevissa ohjelmissa ei ole vielä osumia.'
      if (matches === 1) return 'Tallennettu. Sääntö koskee tähän mennessä 1 tulevaa ohjelmaa.'
      return `Tallennettu. Sääntö koskee tähän mennessä ${matches} tulevaa ohjelmaa.`
    },
    notSaved: (error) => `Ei tallennettu: ${error}`,
  },
}
