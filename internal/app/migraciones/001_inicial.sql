CREATE TABLE usuarios(
  id INTEGER PRIMARY KEY, usuario TEXT NOT NULL UNIQUE COLLATE NOCASE, nombre TEXT NOT NULL, clave TEXT NOT NULL,
  rol TEXT NOT NULL CHECK(rol IN('admin','cuidador')),
  autoriza INTEGER NOT NULL DEFAULT 0, -- autorización interna para alojamientos e introducciones
  activo INTEGER NOT NULL DEFAULT 1, creado TEXT NOT NULL);
CREATE TABLE sesiones(token_hash TEXT PRIMARY KEY, usuario_id INTEGER NOT NULL REFERENCES usuarios(id), vista TEXT NOT NULL);
CREATE TABLE ajustes(clave TEXT PRIMARY KEY, valor TEXT NOT NULL);
INSERT INTO ajustes VALUES
 ('nombre','Protectora'),('dias_observacion','21'),('dias_contactos','21'),('dias_reflexion','7'),
 ('dias_censo','30'),('felv_obligatorio','1'),('minutos_inactividad','30'),
 ('copia_hora','20:00'),('copia_destino',''),('copia_conservar','30');

CREATE TABLE auditoria(
  id INTEGER PRIMARY KEY, fecha TEXT NOT NULL, usuario_id INTEGER, usuario TEXT NOT NULL,
  accion TEXT NOT NULL, entidad TEXT NOT NULL, entidad_id INTEGER, detalle TEXT NOT NULL DEFAULT '');
CREATE INDEX ix_auditoria ON auditoria(entidad,entidad_id);
CREATE TRIGGER auditoria_sin_cambios BEFORE UPDATE ON auditoria BEGIN SELECT RAISE(ABORT,'La auditoría no se puede modificar'); END;
CREATE TRIGGER auditoria_sin_borrado BEFORE DELETE ON auditoria BEGIN SELECT RAISE(ABORT,'La auditoría no se puede borrar'); END;

CREATE TABLE agentes(
  id INTEGER PRIMARY KEY, codigo TEXT NOT NULL UNIQUE, nombre TEXT NOT NULL,
  especie TEXT NOT NULL CHECK(especie IN('perro','gato','ambas')),
  alcance TEXT NOT NULL CHECK(alcance IN('misma_especie','interespecie','zoonotico')),
  transmision TEXT NOT NULL, regla TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 1, vigente_desde TEXT NOT NULL, aprobado_por TEXT NOT NULL DEFAULT '');
INSERT INTO agentes(codigo,nombre,especie,alcance,transmision,regla,vigente_desde) VALUES
 ('FELV','Leucemia felina (FeLV)','gato','misma_especie','Contacto estrecho y saliva; riesgo en convivencia social.','No mezclar positivos con negativos o desconocidos. Test antes de grupos y alojamiento separado.','2027-01-01'),
 ('FIV','Inmunodeficiencia felina (FIV)','gato','misma_especie','Principalmente mordeduras profundas; mayor riesgo en grupos inestables.','Evitar peleas; valorar grupo estable o alojamiento individual. No se aplica el aislamiento de FeLV.','2027-01-01'),
 ('PANLEU','Panleucopenia felina','gato','interespecie','Muy contagiosa y resistente en el ambiente; grave en cachorros.','Aislamiento estricto, desinfección validada contra parvovirus y rastreo de expuestos.','2027-01-01'),
 ('RESPFEL','Herpesvirus / calicivirus felino','gato','misma_especie','Secreciones respiratorias y oculares, contacto y fómites.','Separar sintomáticos; zona respiratoria, utensilios y ropa dedicados.','2027-01-01'),
 ('PARVO','Parvovirosis canina','perro','interespecie','Muy contagiosa, fecal-oral y resistente en el ambiente.','Aislamiento estricto; desinfección específica y evaluación de contactos y vacunación.','2027-01-01'),
 ('CIRDC','Complejo respiratorio canino','perro','misma_especie','Gotas, aerosoles y contacto; brotes en colectividades.','Separar perros con tos; reducir proximidad y revisar ventilación.','2027-01-01'),
 ('MOQUILLO','Moquillo canino','perro','misma_especie','Muy contagioso por secreciones; enfermedad sistémica grave.','Aislamiento estricto, valoración veterinaria y rastreo de contactos.','2027-01-01'),
 ('LEPTO','Leptospirosis','perro','zoonotico','Exposición a orina o agua contaminada.','Equipo de protección, limpieza y gestión veterinaria / salud pública.','2027-01-01'),
 ('TINA','Tiña / dermatofitosis','ambas','zoonotico','Esporas en pelo y ambiente.','Aislamiento dermatológico separado de respiratorios; limpieza ambiental y evaluación de expuestos.','2027-01-01'),
 ('DIGEST','Giardia, coccidios y otros digestivos','ambas','zoonotico','Fecal-oral; contaminación de superficies.','Separar diarreas o positivos según agente; reforzar higiene, análisis y tratamiento.','2027-01-01'),
 ('BORDET','Bordetella bronchiseptica','ambas','interespecie','Vía respiratoria; puede afectar a perros y gatos.','Evaluar especie y riesgo; separar especies no basta.','2027-01-01'),
 ('PARAS','Pulgas y garrapatas','ambas','interespecie','Vectores y ambiente.','Control individual y ambiental; no compartir material sin tratar.','2027-01-01'),
 ('BACT','Heridas / bacterias resistentes','ambas','zoonotico','Variable según agente y secreciones.','Precauciones de contacto y material dedicado según cultivo y veterinario.','2027-01-01');

CREATE TABLE espacios(
  id INTEGER PRIMARY KEY, codigo TEXT NOT NULL UNIQUE COLLATE NOCASE, nombre TEXT NOT NULL,
  tipo TEXT NOT NULL CHECK(tipo IN('ingreso','cuarentena','aislamiento','habitacion','convivencia','patio','especiales','acogida')),
  especie TEXT NOT NULL CHECK(especie IN('perro','gato','ambas')),
  capacidad INTEGER NOT NULL CHECK(capacidad>0),
  estado TEXT NOT NULL DEFAULT 'disponible' CHECK(estado IN('disponible','limpieza','mantenimiento','reservado','cerrado')),
  agente_id INTEGER REFERENCES agentes(id), equipamiento TEXT NOT NULL DEFAULT '', notas TEXT NOT NULL DEFAULT '',
  x INTEGER NOT NULL DEFAULT 0, y INTEGER NOT NULL DEFAULT 0, ancho INTEGER NOT NULL DEFAULT 3, alto INTEGER NOT NULL DEFAULT 2,
  activo INTEGER NOT NULL DEFAULT 1);
CREATE TABLE jaulas(
  id INTEGER PRIMARY KEY, espacio_id INTEGER NOT NULL REFERENCES espacios(id), codigo TEXT NOT NULL,
  capacidad INTEGER NOT NULL DEFAULT 1 CHECK(capacidad>0), activo INTEGER NOT NULL DEFAULT 1, UNIQUE(espacio_id,codigo));

CREATE TABLE animales(
  id INTEGER PRIMARY KEY, especie TEXT NOT NULL CHECK(especie IN('perro','gato')), nombre TEXT NOT NULL,
  sexo TEXT NOT NULL DEFAULT 'desconocido', raza TEXT NOT NULL DEFAULT '', tamano TEXT NOT NULL DEFAULT 'desconocido',
  color TEXT NOT NULL DEFAULT '', nacimiento TEXT, nacimiento_estimado INTEGER NOT NULL DEFAULT 1,
  chip TEXT, chip_fecha TEXT, chip_centro TEXT NOT NULL DEFAULT '', chip_registro TEXT NOT NULL DEFAULT '', chip_verificado INTEGER NOT NULL DEFAULT 0,
  estado TEXT NOT NULL, ingreso TEXT NOT NULL, procedencia TEXT NOT NULL DEFAULT '', municipio TEXT NOT NULL DEFAULT '',
  entregado_por TEXT NOT NULL DEFAULT '', relato TEXT NOT NULL DEFAULT '', grupo_origen TEXT NOT NULL DEFAULT '',
  vacunacion TEXT NOT NULL DEFAULT 'desconocida', esterilizado TEXT NOT NULL DEFAULT 'desconocido',
  felv TEXT NOT NULL DEFAULT 'desconocido', fiv TEXT NOT NULL DEFAULT 'desconocido',
  salud_inicial TEXT NOT NULL DEFAULT '', conducta_inicial TEXT NOT NULL DEFAULT '', descripcion TEXT NOT NULL DEFAULT '',
  foto_id INTEGER, espacio_id INTEGER REFERENCES espacios(id), jaula_id INTEGER REFERENCES jaulas(id),
  salida TEXT, salida_motivo TEXT NOT NULL DEFAULT '', creado TEXT NOT NULL, creado_por INTEGER REFERENCES usuarios(id));
CREATE UNIQUE INDEX ux_chip ON animales(chip) WHERE chip IS NOT NULL;
CREATE INDEX ix_animales_estado ON animales(estado,especie);
CREATE INDEX ix_animales_espacio ON animales(espacio_id);

CREATE TABLE estancias(
  id INTEGER PRIMARY KEY, animal_id INTEGER NOT NULL REFERENCES animales(id), espacio_id INTEGER NOT NULL REFERENCES espacios(id),
  jaula_id INTEGER REFERENCES jaulas(id), anterior_id INTEGER REFERENCES estancias(id), desde TEXT NOT NULL, hasta TEXT,
  motivo TEXT NOT NULL, observaciones TEXT NOT NULL DEFAULT '', usuario_id INTEGER REFERENCES usuarios(id),
  excepcion TEXT NOT NULL DEFAULT '', excepcion_hasta TEXT);
CREATE UNIQUE INDEX ux_una_ubicacion ON estancias(animal_id) WHERE hasta IS NULL;
CREATE INDEX ix_estancias_espacio ON estancias(espacio_id);

CREATE TABLE restricciones(
  id INTEGER PRIMARY KEY, animal_id INTEGER NOT NULL REFERENCES animales(id), tipo TEXT NOT NULL CHECK(tipo IN('cuarentena','aislamiento')),
  agente_id INTEGER REFERENCES agentes(id), certeza TEXT NOT NULL DEFAULT '', medidas TEXT NOT NULL DEFAULT '',
  inicio TEXT NOT NULL, fin_prevista TEXT, clinica TEXT NOT NULL DEFAULT '', consulta TEXT, creado_por INTEGER REFERENCES usuarios(id),
  fin TEXT, fin_clinica TEXT NOT NULL DEFAULT '', fin_consulta TEXT, fin_notas TEXT NOT NULL DEFAULT '', fin_por INTEGER REFERENCES usuarios(id));
CREATE INDEX ix_restricciones ON restricciones(animal_id,fin);

CREATE TABLE eventos_salud(
  id INTEGER PRIMARY KEY, animal_id INTEGER NOT NULL REFERENCES animales(id), tipo TEXT NOT NULL, fecha TEXT NOT NULL,
  origen TEXT NOT NULL CHECK(origen IN('cuidador','veterinario')), clinica TEXT NOT NULL DEFAULT '', descripcion TEXT NOT NULL,
  agente_id INTEGER REFERENCES agentes(id), resultado TEXT NOT NULL DEFAULT '', producto TEXT NOT NULL DEFAULT '',
  dosis TEXT NOT NULL DEFAULT '', frecuencia TEXT NOT NULL DEFAULT '', hasta TEXT, peso REAL, temperatura REAL,
  proxima TEXT, proxima_hecha TEXT, proxima_por INTEGER REFERENCES usuarios(id),
  corrige_id INTEGER REFERENCES eventos_salud(id), creado TEXT NOT NULL, creado_por INTEGER REFERENCES usuarios(id));
CREATE INDEX ix_eventos ON eventos_salud(animal_id,fecha);
CREATE TRIGGER eventos_sin_borrado BEFORE DELETE ON eventos_salud BEGIN SELECT RAISE(ABORT,'El historial veterinario no se puede borrar'); END;
CREATE TRIGGER eventos_inmutables BEFORE UPDATE OF animal_id,tipo,fecha,origen,clinica,descripcion,agente_id,resultado,producto,dosis,frecuencia,hasta,peso,temperatura,proxima,corrige_id,creado,creado_por
  ON eventos_salud BEGIN SELECT RAISE(ABORT,'El historial veterinario no se puede modificar'); END;

CREATE TABLE observaciones(
  id INTEGER PRIMARY KEY, animal_id INTEGER NOT NULL REFERENCES animales(id), fecha TEXT NOT NULL, tipo TEXT NOT NULL,
  texto TEXT NOT NULL, usuario_id INTEGER REFERENCES usuarios(id));
CREATE INDEX ix_observaciones ON observaciones(animal_id,fecha);
CREATE TABLE conducta(
  id INTEGER PRIMARY KEY, animal_id INTEGER NOT NULL REFERENCES animales(id), fecha TEXT NOT NULL, ambito TEXT NOT NULL,
  valor TEXT NOT NULL, confianza TEXT NOT NULL, detonantes TEXT NOT NULL DEFAULT '', notas TEXT NOT NULL DEFAULT '',
  usuario_id INTEGER REFERENCES usuarios(id));
CREATE INDEX ix_conducta ON conducta(animal_id,ambito);
CREATE TABLE relaciones(
  animal_a INTEGER NOT NULL REFERENCES animales(id), animal_b INTEGER NOT NULL REFERENCES animales(id),
  valor TEXT NOT NULL CHECK(valor IN('compatible','incompatible')), motivo TEXT NOT NULL, fecha TEXT NOT NULL,
  usuario_id INTEGER REFERENCES usuarios(id), PRIMARY KEY(animal_a,animal_b), CHECK(animal_a<animal_b));

CREATE TABLE introducciones(
  id INTEGER PRIMARY KEY, animal_id INTEGER NOT NULL REFERENCES animales(id), espacio_id INTEGER NOT NULL REFERENCES espacios(id),
  companeros TEXT NOT NULL, inicio TEXT NOT NULL, fase INTEGER NOT NULL DEFAULT 1 CHECK(fase BETWEEN 1 AND 3),
  estado TEXT NOT NULL DEFAULT 'en_curso' CHECK(estado IN('en_curso','integrado','retirado')), usuario_id INTEGER REFERENCES usuarios(id));
CREATE UNIQUE INDEX ux_introduccion ON introducciones(animal_id) WHERE estado='en_curso';
CREATE TABLE introduccion_pasos(
  id INTEGER PRIMARY KEY, introduccion_id INTEGER NOT NULL REFERENCES introducciones(id), fecha TEXT NOT NULL, fase INTEGER NOT NULL,
  accion TEXT NOT NULL, observaciones TEXT NOT NULL, usuario_id INTEGER REFERENCES usuarios(id));

-- No hay ninguna tabla ni campo para la identidad del adoptante: esos datos viven solo en el contrato en papel.
CREATE TABLE adopciones(
  id INTEGER PRIMARY KEY, animal_id INTEGER NOT NULL REFERENCES animales(id), creada TEXT NOT NULL, creada_por INTEGER REFERENCES usuarios(id),
  estado TEXT NOT NULL DEFAULT 'abierta' CHECK(estado IN('abierta','formalizada','completada','denegada','cancelada','devuelta')),
  valoracion TEXT NOT NULL DEFAULT 'pendiente' CHECK(valoracion IN('pendiente','falta_info','aprobada','denegada')),
  valoracion_motivo TEXT NOT NULL DEFAULT '', valoracion_por INTEGER REFERENCES usuarios(id), notas TEXT NOT NULL DEFAULT '',
  visita1_prevista TEXT, visita1 TEXT, visita1_resultado TEXT NOT NULL DEFAULT '', visita1_notas TEXT NOT NULL DEFAULT '',
  visita2_prevista TEXT, contrato TEXT UNIQUE, contrato_firma TEXT, contrato_archivado INTEGER NOT NULL DEFAULT 0,
  transporte INTEGER NOT NULL DEFAULT 0, documentacion INTEGER NOT NULL DEFAULT 0, equipamiento TEXT NOT NULL DEFAULT '',
  reflexion_motivo TEXT NOT NULL DEFAULT '', fecha TEXT, chip_limite TEXT,
  aiac TEXT, aiac_por INTEGER REFERENCES usuarios(id), censo TEXT, censo_por INTEGER REFERENCES usuarios(id),
  cierre TEXT, cierre_motivo TEXT NOT NULL DEFAULT '');
CREATE UNIQUE INDEX ux_una_adopcion ON adopciones(animal_id) WHERE estado IN('formalizada','completada');
CREATE UNIQUE INDEX ux_una_reserva ON adopciones(animal_id) WHERE estado='abierta' AND valoracion='aprobada';
CREATE TABLE seguimientos(
  id INTEGER PRIMARY KEY, adopcion_id INTEGER NOT NULL REFERENCES adopciones(id), numero INTEGER NOT NULL, prevista TEXT NOT NULL,
  hecho TEXT, hecho_por INTEGER REFERENCES usuarios(id), notas TEXT NOT NULL DEFAULT '', UNIQUE(adopcion_id,numero));

CREATE TABLE productos(
  id INTEGER PRIMARY KEY, nombre TEXT NOT NULL UNIQUE COLLATE NOCASE, categoria TEXT NOT NULL, especie TEXT NOT NULL DEFAULT 'ambas',
  unidad TEXT NOT NULL, minimo REAL NOT NULL DEFAULT 0, ubicacion TEXT NOT NULL DEFAULT '', activo INTEGER NOT NULL DEFAULT 1);
CREATE TABLE lotes(
  id INTEGER PRIMARY KEY, producto_id INTEGER NOT NULL REFERENCES productos(id), origen TEXT NOT NULL CHECK(origen IN('compra','donacion','ajuste')),
  fecha TEXT NOT NULL, cantidad REAL NOT NULL CHECK(cantidad>0), restante REAL NOT NULL CHECK(restante>=0),
  coste_cent INTEGER NOT NULL DEFAULT 0, -- importe total del lote (valor estimado si es donación)
  lote TEXT NOT NULL DEFAULT '', caducidad TEXT, condicion TEXT NOT NULL DEFAULT '', notas TEXT NOT NULL DEFAULT '', usuario_id INTEGER REFERENCES usuarios(id));
CREATE INDEX ix_lotes ON lotes(producto_id);
CREATE TABLE salidas(
  id INTEGER PRIMARY KEY, lote_id INTEGER NOT NULL REFERENCES lotes(id), fecha TEXT NOT NULL, tipo TEXT NOT NULL CHECK(tipo IN('consumo','perdida','ajuste')),
  cantidad REAL NOT NULL CHECK(cantidad>0), espacio_id INTEGER REFERENCES espacios(id), animal_id INTEGER REFERENCES animales(id),
  notas TEXT NOT NULL DEFAULT '', usuario_id INTEGER REFERENCES usuarios(id));
CREATE TABLE pedidos(
  id INTEGER PRIMARY KEY, producto_id INTEGER NOT NULL REFERENCES productos(id), cantidad REAL NOT NULL CHECK(cantidad>0),
  prioridad TEXT NOT NULL DEFAULT 'normal', estado TEXT NOT NULL DEFAULT 'pendiente' CHECK(estado IN('pendiente','solicitado','recibido','cancelado')),
  recibido REAL NOT NULL DEFAULT 0, notas TEXT NOT NULL DEFAULT '', creado TEXT NOT NULL, usuario_id INTEGER REFERENCES usuarios(id));
CREATE TABLE apuntes(
  id INTEGER PRIMARY KEY, tipo TEXT NOT NULL CHECK(tipo IN('ingreso','gasto')), fecha TEXT NOT NULL, importe_cent INTEGER NOT NULL CHECK(importe_cent>0),
  categoria TEXT NOT NULL, concepto TEXT NOT NULL, medio TEXT NOT NULL, justificante TEXT NOT NULL DEFAULT '',
  animal_id INTEGER REFERENCES animales(id), adopcion_id INTEGER REFERENCES adopciones(id), lote_id INTEGER REFERENCES lotes(id),
  anulado TEXT, anulado_motivo TEXT NOT NULL DEFAULT '', creado TEXT NOT NULL, usuario_id INTEGER REFERENCES usuarios(id));
CREATE INDEX ix_apuntes ON apuntes(fecha);
CREATE TRIGGER apuntes_sin_borrado BEFORE DELETE ON apuntes BEGIN SELECT RAISE(ABORT,'Los apuntes se anulan, no se borran'); END;

CREATE TABLE adjuntos(
  id INTEGER PRIMARY KEY, archivo TEXT NOT NULL UNIQUE, nombre TEXT NOT NULL, mime TEXT NOT NULL, tamano INTEGER NOT NULL, clase TEXT NOT NULL,
  animal_id INTEGER REFERENCES animales(id), evento_id INTEGER REFERENCES eventos_salud(id), apunte_id INTEGER REFERENCES apuntes(id),
  fecha TEXT NOT NULL, usuario_id INTEGER REFERENCES usuarios(id));
CREATE TABLE copias(id INTEGER PRIMARY KEY, fecha TEXT NOT NULL, ok INTEGER NOT NULL, archivo TEXT NOT NULL DEFAULT '', tamano INTEGER NOT NULL DEFAULT 0, error TEXT NOT NULL DEFAULT '', origen TEXT NOT NULL);
