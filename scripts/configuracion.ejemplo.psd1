# PLANTILLA DE CONFIGURACIÓN DEL SERVIDOR
#
# 1. Copia este archivo en la misma carpeta con el nombre  configuracion.psd1
# 2. Cambia ahí los valores. Este archivo de ejemplo déjalo como está.
#
# configuracion.psd1 está excluido de GitHub: tus valores no se publican.
# No escribas contraseñas en ninguno de los dos; el instalador las pide cuando hacen falta.
@{
    # Número que va al final de la dirección (http://SERVIDOR:8080).
    # Cámbialo solo si otro programa ya usa el 8080.
    Puerto  = 8080

    # $true cifra la conexión. Recomendado si los equipos se conectan por wifi.
    Https   = $false

    # Déjalo vacío salvo que las copias de seguridad vayan a otro ordenador de la red.
    # En ese caso escribe la cuenta de Windows con permiso en esa carpeta,
    # con esta forma:  'NOMBRE-DEL-SERVIDOR\USUARIO-PARA-COPIAS'
    Usuario = ''
}
